package errors

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
)

func Handle404(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	log.Printf("404 - Page not found: %s", r.URL.Path)

	w.Header().Set("Content-Type", "text/html")

	// htmlContent sample
	htmlContent := `
	<!DOCTYPE html>
<html>
<head>
    <title>404 - Page Not Found</title>
    <style>
        body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
        h1 { color: #e74c3c; }
    </style>
</head>
<body>
    <h1>404 - Page Not Found</h1>
    <p>The page you're looking for doesn't exist.</p>
    <a href="/">Go back to home</a>
</body>
</html>`

	w.Write([]byte(htmlContent))
}

func Handle401(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
	log.Printf("401 - Unauthorized access attempt: %s", r.URL.Path)

	w.Header().Set("Content-Type", "text/html")

	htmlContent := `
	<!DOCTYPE html>
<html>
<head>
    <title>401 - Please Login</title>
    <style>
        body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
        h1 { color: #f39c12; }
        .actions { margin-top: 30px; }
        .actions a { margin: 0 10px; padding: 10px 20px; text-decoration: none; border-radius: 5px; }
        .login-btn { background-color: #3498db; color: white; }
        .home-btn { background-color: #95a5a6; color: white; }
    </style>
</head>
<body>
    <h1>🔒 Please Login</h1>
    <p>You need to be logged in to access this page.</p>
    <div class="actions">
        <a href="/login" class="login-btn">Login</a>
        <a href="/register" class="login-btn">Register</a>
        <a href="/" class="home-btn">Go Home</a>
    </div>
</body>
</html>`

	w.Write([]byte(htmlContent))
}

func Handle400(w http.ResponseWriter, r *http.Request, message string) {
	w.WriteHeader(http.StatusBadRequest)

	log.Printf("400 - Bad request: %s - %s", r.URL.Path, message)

	w.Header().Set("Content-Type", "text/html")

	htmlContent := `
	<!DOCTYPE html>
<html>
<head>
    <title>400 - Bad Request</title>
    <style>
        body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
        h1 { color: #e74c3c; }
        .error-message { background-color: #f8d7da; border: 1px solid #f5c6cb; padding: 15px; margin: 20px auto; max-width: 500px; border-radius: 5px; }
        .actions { margin-top: 30px; }
        .actions a { margin: 0 10px; padding: 10px 20px; text-decoration: none; border-radius: 5px; background-color: #3498db; color: white; }
    </style>
</head>
<body>
    <h1>❌ Invalid Request</h1>
    <div class="error-message">
        <p><strong>Error:</strong> ` + message + `</p>
    </div>
    <p>Please check your input and try again.</p>
    <div class="actions">
        <a href="javascript:history.back()">Go Back</a>
        <a href="/">Go Home</a>
    </div>
</body>
</html>`
	w.Write([]byte(htmlContent))
}

func Handle500(w http.ResponseWriter, r *http.Request, err error) {
	w.WriteHeader(http.StatusInternalServerError)

	log.Printf("500 - Internal server error: %s - Error:%v", r.URL.Path, err)

	w.Header().Set("Content-Type", "text/html")

	htmlContent := `
	<!DOCTYPE html/>
	<html>
	<head>
	<title>500 - Server Error</title>
    <style>
        body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
        h1 { color: #e74c3c; }
        .error-box { background-color: #f8d7da; border: 1px solid #f5c6cb; padding: 20px; margin: 20px auto; max-width: 600px; border-radius: 5px; }
        .actions { margin-top: 30px; }
        .actions a { margin: 0 10px; padding: 10px 20px; text-decoration: none; border-radius: 5px; background-color: #3498db; color: white; }
        .support-info { margin-top: 20px; font-size: 14px; color: #666; }
    </style>
</head>
<body>
    <h1>🚨 Oops! Something went wrong</h1>
    <div class="error-box">
        <p><strong>We're experiencing technical difficulties</strong></p>
        <p>Our team has been notified and is working to fix this issue.</p>
        <p>Please try again in a few minutes.</p>
    </div>
    <div class="actions">
        <a href="javascript:history.back()">Go Back</a>
        <a href="/">Go Home</a>
        <a href="/contact">Report Issue</a>
    </div>
    <div class="support-info">
        <p>If this problem persists, please contact support.</p>
    </div>
</body>
</html>`
	w.Write([]byte(htmlContent))
}

func SendJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	// JSON Response
	jsonResponse := `{"error": "` + message + `", "status": ` + fmt.Sprintf("%d", statusCode) + `}`

	w.Write([]byte(jsonResponse))
}

func HandleDatabaseError(w http.ResponseWriter, r *http.Request, err error) {
	if err == sql.ErrNoRows {
		// Not found in database = 404
		Handle404(w, r)
	} else {
		// other database error = 500
		Handle500(w, r, err)
	}
}

func HandleAuthError(w http.ResponseWriter, r *http.Request, message string) {

	w.WriteHeader(http.StatusUnauthorized)
	log.Printf("401 - Auth error: %s - %s", r.URL.Path, message)

	w.Header().Set("Content-Type", "text/html")

	htmlContent := `
<!DOCTYPE html>
    <html>
    <head>
        <title>Authentication Required</title>
        <style>
            body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
            h1 { color: #f39c12; }
            .auth-message { background-color: #fff3cd; border: 1px solid #ffeaa7; padding: 15px; margin: 20px auto; max-width: 500px; border-radius: 5px; }
            .actions { margin-top: 30px; }
            .actions a { margin: 0 10px; padding: 10px 20px; text-decoration: none; border-radius: 5px; }
            .login-btn { background-color: #3498db; color: white; }
            .home-btn { background-color: #95a5a6; color: white; }
        </style>
    </head>
    <body>
        <h1>🔐 Authentication Required</h1>
        <div class="auth-message">
            <p><strong>` + message + `</strong></p>
        </div>
        <p>Please log in to continue.</p>
        <div class="actions">
            <a href="/login" class="login-btn">Login</a>
            <a href="/register" class="login-btn">Register</a>
            <a href="/" class="home-btn">Go Home</a>
        </div>
    </body>
    </html>`
	w.Write([]byte(htmlContent))
}
