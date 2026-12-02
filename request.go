package cloud_storage

import (
	"io"
)

type (
	HttpRequest struct {
		URL          string
		Host         string
		Method       string
		Uri          string
		Headers      map[string]string
		Params       map[string]interface{}
		Body         io.ReadCloser
		BodySize     int64
		IsNotAuthCal bool
	}

	Callback struct {
		CallbackHost     string            `json:"callbackHost"`
		CallbackUrl      string            `json:"callbackUrl"`
		CallbackMethod   string            `json:"callbackMethod"`
		CallbackBody     map[string]string `json:"callbackBody"`
		CallbackBodyType string            `json:"callbackBodyType"`
		CallbackSync     uint8             `json:"callbackSync"`
	}
)
