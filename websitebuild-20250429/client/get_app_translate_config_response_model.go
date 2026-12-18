// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppTranslateConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAppTranslateConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAppTranslateConfigResponse
	GetStatusCode() *int32
	SetBody(v *GetAppTranslateConfigResponseBody) *GetAppTranslateConfigResponse
	GetBody() *GetAppTranslateConfigResponseBody
}

type GetAppTranslateConfigResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAppTranslateConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAppTranslateConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAppTranslateConfigResponse) GoString() string {
	return s.String()
}

func (s *GetAppTranslateConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAppTranslateConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAppTranslateConfigResponse) GetBody() *GetAppTranslateConfigResponseBody {
	return s.Body
}

func (s *GetAppTranslateConfigResponse) SetHeaders(v map[string]*string) *GetAppTranslateConfigResponse {
	s.Headers = v
	return s
}

func (s *GetAppTranslateConfigResponse) SetStatusCode(v int32) *GetAppTranslateConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAppTranslateConfigResponse) SetBody(v *GetAppTranslateConfigResponseBody) *GetAppTranslateConfigResponse {
	s.Body = v
	return s
}

func (s *GetAppTranslateConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
