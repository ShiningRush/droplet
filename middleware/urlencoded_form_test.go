package middleware_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/shiningrush/droplet"
	"github.com/shiningrush/droplet/core"
	"github.com/shiningrush/droplet/middleware"
	"github.com/stretchr/testify/require"
)

func TestURLEncodedForm(t *testing.T) {
	type count int
	type input struct {
		Explicit string `auto_read:"user_name,body"`
		Name     string `auto_read:"user_name"`
		BodyOnly string `auto_read:"missing"`
		Count    count
		Enabled  bool
		Data     []byte
		Query    string `auto_read:"user_name,query"`
		Raw      []byte `auto_read:"@body"`
	}
	const body = "user_name=%E6%9D%8E+%2B+Lee&user_name=second&count=42&enabled=true&data=a%26b&%40body=ignored"
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/?user_name=query&missing=fromQuery", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")
			ctx, err := bindForm(req, input{})
			require.NoError(t, err)
			require.Equal(t, &input{
				Explicit: "李 + Lee",
				Name:     "李 + Lee",
				Count:    42,
				Enabled:  true,
				Data:     []byte("a&b"),
				Query:    "query",
				Raw:      []byte(body),
			}, ctx.Input())
			remaining, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			require.Equal(t, body, string(remaining))
		})
	}
}

func TestURLEncodedFormRejectsInvalidInput(t *testing.T) {
	type id int
	type idPtr *id
	type input struct {
		Count int
		Key   idPtr
	}
	for _, body := range []string{"count=3&bad=%zz", "count=oops", "key=42"} {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			ctx, err := bindForm(req, input{})
			require.Error(t, err)
			require.Nil(t, ctx.Input())
		})
	}
}

func bindForm(req *http.Request, input interface{}) (core.Context, error) {
	ctx := core.NewContextWithReq(req)
	ctx.Set(middleware.KeyHttpRequest, req)
	mw := middleware.NewHttpInputMiddleWare(middleware.HttpInputOption{
		InputType: reflect.TypeOf(input),
		Codecs:    droplet.Option.Codec,
	})
	mw.SetNext(core.NewHandlerMiddleware(func(ctx core.Context) (interface{}, error) {
		return ctx.Input(), nil
	}))
	return ctx, mw.Handle(ctx)
}
