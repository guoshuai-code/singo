package test

import (
	"fmt"
	"net/http"
	"singo/util"
	"testing"

	"github.com/gavv/httpexpect"
)

// getHttpExpect returns an HttpExpect instance.
func getHttpExpect(t *testing.T) *httpexpect.Expect {
	// Configuration.
	e := httpexpect.WithConfig(httpexpect.Config{
		Client: &http.Client{
			Transport: httpexpect.NewBinder(s),
			Jar:       httpexpect.NewJar(),
		},
		Reporter: httpexpect.NewAssertReporter(t),
		Printers: []httpexpect.Printer{
			httpexpect.NewDebugPrinter(t, true),
		},
	})
	return e
}

// Basic test to ensure the service can run.
func TestQngUserLogin(t *testing.T) {
	e := getHttpExpect(t)

	obj := e.POST("/api/v1/ping").
		Expect().
		Status(http.StatusOK).JSON().Object()

	obj.Value("msg").Equal("Pong")
}

// Login and registration.
func TestUserAPI(t *testing.T) {
	e := getHttpExpect(t)

	nickName := util.RandStringRunes(8)
	userName := util.RandStringRunes(8)
	pwd := "12345678"
	data := map[string]interface{}{
		"nickname":         nickName,
		"user_name":        userName,
		"password":         pwd,
		"password_confirm": pwd,
	}

	// Verify registration.
	obj := e.POST("/api/v1/user/register").
		WithHeader("Content-Type", "application/json").
		WithJSON(data).
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	resData := obj.Value("data").Object()
	resData.Value("user_name").Equal(userName)
	resData.Value("nickname").Equal(nickName)

	// Verify that login fails with an incorrect password.
	obj = e.POST("/api/v1/user/login").
		WithHeader("Content-Type", "application/json").
		WithJSON(map[string]interface{}{
			"user_name": userName,
			"password":  "66666666",
		}).
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(40001)

	// Verify that login succeeds with the correct password.
	obj = e.POST("/api/v1/user/login").
		WithHeader("Content-Type", "application/json").
		WithJSON(map[string]interface{}{
			"user_name": userName,
			"password":  pwd,
		}).
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	resData = obj.Value("data").Object()
	resData.Value("user_name").Equal(userName)
	resData.Value("nickname").Equal(nickName)
}

// Show a single user and a paginated user list.
func TestUserShowAndListAPI(t *testing.T) {
	e := getHttpExpect(t)

	nickName := util.RandStringRunes(8)
	userName := util.RandStringRunes(8)
	pwd := "12345678"

	// Create a user to look up.
	obj := e.POST("/api/v1/user/register").
		WithHeader("Content-Type", "application/json").
		WithJSON(map[string]interface{}{
			"nickname":         nickName,
			"user_name":        userName,
			"password":         pwd,
			"password_confirm": pwd,
		}).
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	userID := int(obj.Value("data").Object().Value("id").Number().Raw())

	// Fetch the user by ID.
	obj = e.GET(fmt.Sprintf("/api/v1/user/%d", userID)).
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	obj.Value("data").Object().Value("user_name").Equal(userName)

	// Fetching a missing user returns 404.
	obj = e.GET("/api/v1/user/999999999").
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(404)

	// Fetch a paginated list.
	obj = e.GET("/api/v1/users").
		WithQuery("page", 1).
		WithQuery("page_size", 2).
		Expect().
		Status(http.StatusOK).JSON().Object()
	obj.Value("code").Equal(0)
	data := obj.Value("data").Object()
	data.Value("users").Array().NotEmpty()
	data.Value("pagination").Object().Value("page").Equal(1)
	data.Value("pagination").Object().Value("page_size").Equal(2)
	data.Value("pagination").Object().Value("total").Number().NotEqual(0)
}
