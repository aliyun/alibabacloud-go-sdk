// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetUserPropertiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetUserPropertiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetUserPropertiesResponse
	GetStatusCode() *int32
	SetBody(v *SetUserPropertiesResponseBody) *SetUserPropertiesResponse
	GetBody() *SetUserPropertiesResponseBody
}

type SetUserPropertiesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetUserPropertiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetUserPropertiesResponse) String() string {
	return dara.Prettify(s)
}

func (s SetUserPropertiesResponse) GoString() string {
	return s.String()
}

func (s *SetUserPropertiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetUserPropertiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetUserPropertiesResponse) GetBody() *SetUserPropertiesResponseBody {
	return s.Body
}

func (s *SetUserPropertiesResponse) SetHeaders(v map[string]*string) *SetUserPropertiesResponse {
	s.Headers = v
	return s
}

func (s *SetUserPropertiesResponse) SetStatusCode(v int32) *SetUserPropertiesResponse {
	s.StatusCode = &v
	return s
}

func (s *SetUserPropertiesResponse) SetBody(v *SetUserPropertiesResponseBody) *SetUserPropertiesResponse {
	s.Body = v
	return s
}

func (s *SetUserPropertiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
