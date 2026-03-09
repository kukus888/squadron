package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gopkg.in/natefinch/lumberjack.v2"

	"kukus888/squadron/v2/services"
)

//go:embed web
var webResources embed.FS

//go:embed web/static
var staticResources embed.FS

var Engine *gin.Engine

// Initialize and start the web server
func WebServer(app *ApplicationConfiguration, loggerWriter *lumberjack.Logger) {
	slogLevel := slog.LevelInfo
	switch app.WebServer.Mode {
	case "debug", "test":
		gin.SetMode(gin.DebugMode)
		Engine = gin.New()
		slogLevel = slog.LevelDebug
		Engine.Use(ErrorHandler())
		// Set default jwt key for debugging
		services.SetJWTKey([]byte("debug-jwt-key-do-not-use-in-production"))
	case "release":
		gin.SetMode(gin.ReleaseMode)
		Engine = gin.New()
	default:
		panic("Invalid web server mode: " + app.WebServer.Mode + ". Allowed values are: debug, release, test")
	}
	// Initialize the Gin engine with the specified mode and logging level
	log := slog.New(slog.NewJSONHandler(loggerWriter, &slog.HandlerOptions{
		Level: slogLevel,
	})).With("component", "webserver")
	log.Info("Starting web server", "mode", app.WebServer.Mode, "address", app.WebServer.Address)
	Engine.Use(gin.Recovery())
	// Set up logging middleware
	Engine.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(params gin.LogFormatterParams) string {
			log := make(map[string]interface{})

			log["status_code"] = params.StatusCode
			log["method"] = params.Method
			log["path"] = fmt.Sprintf("%s", params.Path) // Needed to format u/xxxx chars to readable chars
			log["time"] = params.TimeStamp.Format(time.RFC3339)
			log["remote_addr"] = params.ClientIP
			log["response_time"] = params.Latency.String()
			var buf bytes.Buffer
			enc := json.NewEncoder(&buf)
			enc.SetEscapeHTML(false)
			enc.Encode(log)
			return buf.String()
		},
		Output: loggerWriter,
	}))
	// TODO: Custom 40x
	//Engine.NoRoute(handlers.NotFound)
	Engine.FuncMap["title"] = func(s string) string {
		if len(s) == 0 {
			return s
		}
		return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
	}
	Engine.FuncMap["lower"] = strings.ToLower
	Engine.FuncMap["printf"] = fmt.Sprintf

	if app.WebServer.Mode == "release" {
		LoadHTMLFromEmbedFS(Engine, webResources, "*")
		staticFS, err := fs.Sub(staticResources, "web/static") // Strip the web/static from the front
		if err != nil {
			panic("Failed to create sub filesystem: " + err.Error())
		}
		Engine.StaticFS("/static", http.FS(staticFS))
	} else {
		Engine.LoadHTMLGlob("./web/templates/*/*.html")
		Engine.Static("/static", "./web/static")
	}

	var err error
	if app.WebServer.TLS.Enabled {
		slog.Debug("Starting web server with TLS")
		err = Engine.RunTLS(app.WebServer.Address, app.WebServer.TLS.CertPath, app.WebServer.TLS.KeyPath)
	} else {
		err = Engine.Run(app.WebServer.Address)
	}
	panic(err.Error())
}

// Loads HTML templates from an embedded filesystem and adds them to the root template
func LoadHTMLFromEmbedFS(engine *gin.Engine, embedFS embed.FS, pattern string) {
	root := template.New("")
	tmpl := template.Must(root, LoadAndAddToRoot(engine.FuncMap, root, embedFS, pattern))
	engine.SetHTMLTemplate(tmpl)
}

// Loads templates from an embedded filesystem and adds them to the provided root template
func LoadAndAddToRoot(funcMap template.FuncMap, rootTemplate *template.Template, embedFS embed.FS, pattern string) error {
	pattern = strings.ReplaceAll(pattern, ".", "\\.")
	pattern = strings.ReplaceAll(pattern, "*", ".*")

	err := fs.WalkDir(embedFS, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if matched, _ := regexp.MatchString(pattern, path); !d.IsDir() && matched {
			data, readErr := embedFS.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			t := rootTemplate.New(path).Funcs(funcMap)
			if _, parseErr := t.Parse(string(data)); parseErr != nil {
				return parseErr
			}
		}
		return nil
	})
	return err
}

// ErrorHandler captures errors and returns a consistent JSON error response
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // Step1: Process the request first.

		// Step2: Check if any errors were added to the context
		if len(c.Errors) > 0 {
			// Step3: Use the last error
			err := c.Errors.Last().Err

			// Step4: Respond with a generic error message
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": err.Error(),
			})
		}

		// Any other steps if no errors are found
	}
}

// Middleware to check JWT token and set user context
// This middleware should be used for routes that require authentication
// Gets the token from the Authorization header, or from a cookie if not present
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			cookie, err := c.Cookie("token")
			if err == nil {
				tokenString = cookie
			} else {
				c.String(403, "Forbidden") // No token provided
				return
			}
		}

		claims := &services.Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
			return services.GetJWTKeyProvider().Key, nil
		})

		if err != nil || !token.Valid {
			c.String(403, "Forbidden") // Invalid token
			return
		}

		// Check if the token is expiring soon (5 minutes)
		if time.Until(claims.ExpiresAt.Time) < 5*time.Minute {
			newTokenString, err := services.RegenerateToken(claims)
			if err == nil {
				// Set the new token in the cookie
				c.SetCookie("token", newTokenString, 3600, "/", "", false, true)
			}
		}

		// Set user information in the context
		c.Set("username", claims.Username)
		c.Set("user_id", claims.UserID)

		c.Next()
	}
}

// RBAC Middleware to check user roles for RBAC
// db - the database connection pool
// requiredRole - the role that the user must have to access the route
// If the user does not have the required role, a 403 Forbidden response is returned
func RequireRole(db *pgxpool.Pool, requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.MustGet("user_id").(uint64)
		user, err := Storer.GetUserById(userId)
		if err != nil || user == nil {
			c.String(403, "Forbidden") // User not found
			return
		}
		hasRole, err := Storer.HasRoleByName(userId, requiredRole)
		if err != nil || !hasRole {
			c.String(403, "Forbidden") // User does not have the required role
			return
		}

		c.Next()
	}
}
