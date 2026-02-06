package handlers

import (
	"net/http"
	"time"

	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

const (
	authCookieDuration = 30 * 24 * time.Hour // 30 days for "remember me"
	sessionDuration    = 24 * time.Hour      // 24 hours for regular sessions
)

func registerAuthRoutes(se *core.ServeEvent) {
	// Login routes
	se.Router.GET("/login", requireGuest(showLogin))
	se.Router.POST("/login", requireGuest(handleLogin))

	// Registration routes
	se.Router.GET("/register", requireGuest(showRegister))
	se.Router.POST("/register", requireGuest(handleRegister))

	// Logout route
	se.Router.GET("/logout", handleLogout)
}

// showLogin renders the login form.
func showLogin(e *core.RequestEvent) error {
	html, err := templates.RenderAuth("login.html", templates.Data{
		"Title": "Login",
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleLogin processes the login form submission.
func handleLogin(e *core.RequestEvent) error {
	email := e.Request.FormValue("email")
	password := e.Request.FormValue("password")
	remember := e.Request.FormValue("remember") == "on"

	// Find user by email
	user, err := e.App.FindAuthRecordByEmail("users", email)
	if err != nil {
		return renderLoginError(e, email, remember, "Invalid email or password")
	}

	// Verify password
	if !user.ValidatePassword(password) {
		return renderLoginError(e, email, remember, "Invalid email or password")
	}

	// Create auth token
	var token string
	var maxAge int
	if remember {
		// Use static token with extended duration for "remember me"
		token, err = user.NewStaticAuthToken(authCookieDuration)
		maxAge = int(authCookieDuration.Seconds())
	} else {
		// Use regular auth token (duration from collection settings)
		token, err = user.NewAuthToken()
		maxAge = int(sessionDuration.Seconds())
	}
	if err != nil {
		return renderLoginError(e, email, remember, "Failed to create session")
	}

	// Set auth cookie
	e.SetCookie(&http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   e.Request.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	})

	// Check if user has teams, auto-select if exactly one
	teams, err := getUserTeams(e.App, user.Id)
	if err != nil || len(teams) == 0 {
		// No teams, redirect to teams page to create one
		return e.Redirect(http.StatusFound, "/teams")
	}

	if len(teams) == 1 {
		// Auto-select the only team
		setActiveTeam(e, teams[0].ID())
		return e.Redirect(http.StatusFound, "/dashboard")
	}

	// Multiple teams, let user choose
	return e.Redirect(http.StatusFound, "/teams")
}

func renderLoginError(e *core.RequestEvent, email string, remember bool, errorMsg string) error {
	html, err := templates.RenderAuth("login.html", templates.Data{
		"Title":    "Login",
		"Error":    errorMsg,
		"Email":    email,
		"Remember": remember,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showRegister renders the registration form.
func showRegister(e *core.RequestEvent) error {
	html, err := templates.RenderAuth("register.html", templates.Data{
		"Title": "Register",
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleRegister processes the registration form submission.
func handleRegister(e *core.RequestEvent) error {
	name := e.Request.FormValue("name")
	email := e.Request.FormValue("email")
	password := e.Request.FormValue("password")
	passwordConfirm := e.Request.FormValue("password_confirm")

	// Validate passwords match
	if password != passwordConfirm {
		return renderRegisterError(e, name, email, "Passwords do not match")
	}

	// Validate password length
	if len(password) < 8 {
		return renderRegisterError(e, name, email, "Password must be at least 8 characters")
	}

	// Get users collection
	collection, err := e.App.FindCollectionByNameOrId("users")
	if err != nil {
		return renderRegisterError(e, name, email, "Registration is not available")
	}

	// Create new user record
	user := core.NewRecord(collection)
	user.SetEmail(email)
	user.SetPassword(password)
	user.Set("name", name)

	// Save the user
	if err := e.App.Save(user); err != nil {
		// Check for duplicate email
		if existingUser, _ := e.App.FindAuthRecordByEmail("users", email); existingUser != nil {
			return renderRegisterError(e, name, email, "An account with this email already exists")
		}
		return renderRegisterError(e, name, email, "Failed to create account")
	}

	// Auto-login after registration
	token, err := user.NewAuthToken()
	if err != nil {
		// Registration succeeded but auto-login failed, redirect to login
		return e.Redirect(http.StatusFound, "/login")
	}

	// Set auth cookie
	e.SetCookie(&http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   e.Request.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionDuration.Seconds()),
	})

	// Redirect to teams page (user needs to create/join a team)
	return e.Redirect(http.StatusFound, "/teams")
}

func renderRegisterError(e *core.RequestEvent, name, email, errorMsg string) error {
	html, err := templates.RenderAuth("register.html", templates.Data{
		"Title": "Register",
		"Error": errorMsg,
		"Name":  name,
		"Email": email,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleLogout clears the session and redirects to login.
func handleLogout(e *core.RequestEvent) error {
	// Clear the auth cookie
	e.SetCookie(&http.Cookie{
		Name:     authCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   e.Request.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1, // Delete the cookie
	})

	// Clear the team cookie
	clearActiveTeam(e)

	return e.Redirect(http.StatusFound, "/login")
}
