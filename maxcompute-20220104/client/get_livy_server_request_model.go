// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLivyServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRefreshToken(v bool) *GetLivyServerRequest
	GetRefreshToken() *bool
}

type GetLivyServerRequest struct {
	// Specifies whether to refresh the access token of the Livy server. If you set this parameter to true, a new token is generated. If this parameter is omitted or set to false, the server is directly queried.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	RefreshToken *bool `json:"refresh_token,omitempty" xml:"refresh_token,omitempty"`
}

func (s GetLivyServerRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLivyServerRequest) GoString() string {
	return s.String()
}

func (s *GetLivyServerRequest) GetRefreshToken() *bool {
	return s.RefreshToken
}

func (s *GetLivyServerRequest) SetRefreshToken(v bool) *GetLivyServerRequest {
	s.RefreshToken = &v
	return s
}

func (s *GetLivyServerRequest) Validate() error {
	return dara.Validate(s)
}
