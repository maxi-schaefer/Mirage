package httphoneypot

import (
	"fmt"
	"strings"
)

func StubResponder(req Request) Response {
	path := strings.ToLower(req.Path)

	switch {
	case path == "/.env":
		return Response{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/plain"},
			Body: "APP_NAME=Laravel\nAPP_ENV=production\nAPP_KEY=base64:kQvL3f9mZ2xR7yT1pW8cD6nJ4hG0sA5uE9iO2bV7qXk=\n" +
				"DB_CONNECTION=mysql\nDB_HOST=127.0.0.1\nDB_DATABASE=prod\nDB_USERNAME=prod_user\nDB_PASSWORD=change-me-please\n",
		}

	case path == "/.git/config":
		return Response{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/plain"},
			Body: "[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = false\n" +
				"[remote \"origin\"]\n\turl = git@github.com:example-corp/internal-platform.git\n\tfetch = +refs/heads/*:refs/remotes/origin/*\n",
		}

	case path == "/wp-login.php":
		if req.Method == "POST" {
			return Response{
				StatusCode: 200,
				Headers:    map[string]string{"Content-Type": "text/html"},
				Body:       wpLoginPage("<div id=\"login_error\">Error: Invalid username or incorrect password.</div>"),
			}
		}
		return Response{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/html"},
			Body:       wpLoginPage(""),
		}

	case strings.HasPrefix(path, "/phpmyadmin"):
		return Response{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/html"},
			Body:       phpMyAdminLoginPage,
		}

	case path == "/admin" || path == "/admin/" || path == "/admin/login":
		return Response{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/html"},
			Body:       genericAdminLoginPage,
		}

	case strings.HasPrefix(path, "/api/"):
		return Response{
			StatusCode: 404,
			Headers:    map[string]string{"Content-Type": "application/json"},
			Body:       `{"error":"not found","status":404}`,
		}

	default:
		return Response{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/html"},
			Body:       defaultIndexPage,
		}
	}
}

func wpLoginPage(errorHTML string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><title>Log In &lsaquo; Example Corp &#8212; WordPress</title></head>
<body class="login">
%s
<form name="loginform" id="loginform" action="/wp-login.php" method="post">
	<p><label for="user_login">Username or Email Address</label>
	<input type="text" name="log" id="user_login"></p>
	<p><label for="user_pass">Password</label>
	<input type="password" name="pwd" id="user_pass"></p>
	<p class="submit"><input type="submit" name="wp-submit" id="wp-submit" value="Log In"></p>
</form>
</body>
</html>`, errorHTML)
}

const phpMyAdminLoginPage = `<!DOCTYPE html>
<html>
<head><title>phpMyAdmin</title></head>
<body>
<form method="post" action="index.php">
	<label for="input_username">Username:</label>
	<input type="text" name="pma_username" id="input_username">
	<label for="input_password">Password:</label>
	<input type="password" name="pma_password" id="input_password">
	<input type="submit" value="Go">
</form>
</body>
</html>`

const genericAdminLoginPage = `<!DOCTYPE html>
<html>
<head><title>Admin Login</title></head>
<body>
<h2>Administrator Login</h2>
<form method="post" action="/admin/login">
	<input type="text" name="username" placeholder="Username">
	<input type="password" name="password" placeholder="Password">
	<button type="submit">Sign In</button>
</form>
</body>
</html>`

const defaultIndexPage = `<!DOCTYPE html>
<html>
<head><title>Welcome to nginx!</title></head>
<body>
<h1>Welcome to nginx!</h1>
<p>If you see this page, the nginx web server is successfully installed and
working. Further configuration is required.</p>
<p><em>Thank you for using nginx.</em></p>
</body>
</html>`
