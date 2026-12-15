// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAccessControlSettingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAccessControlSettingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAccessControlSettingsResponse
	GetStatusCode() *int32
	SetBody(v *GetAccessControlSettingsResponseBody) *GetAccessControlSettingsResponse
	GetBody() *GetAccessControlSettingsResponseBody
}

type GetAccessControlSettingsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAccessControlSettingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAccessControlSettingsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAccessControlSettingsResponse) GoString() string {
	return s.String()
}

func (s *GetAccessControlSettingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAccessControlSettingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAccessControlSettingsResponse) GetBody() *GetAccessControlSettingsResponseBody {
	return s.Body
}

func (s *GetAccessControlSettingsResponse) SetHeaders(v map[string]*string) *GetAccessControlSettingsResponse {
	s.Headers = v
	return s
}

func (s *GetAccessControlSettingsResponse) SetStatusCode(v int32) *GetAccessControlSettingsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAccessControlSettingsResponse) SetBody(v *GetAccessControlSettingsResponseBody) *GetAccessControlSettingsResponse {
	s.Body = v
	return s
}

func (s *GetAccessControlSettingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
