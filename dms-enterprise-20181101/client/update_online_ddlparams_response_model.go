// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOnlineDDLParamsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateOnlineDDLParamsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateOnlineDDLParamsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateOnlineDDLParamsResponseBody) *UpdateOnlineDDLParamsResponse
	GetBody() *UpdateOnlineDDLParamsResponseBody
}

type UpdateOnlineDDLParamsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateOnlineDDLParamsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateOnlineDDLParamsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateOnlineDDLParamsResponse) GoString() string {
	return s.String()
}

func (s *UpdateOnlineDDLParamsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateOnlineDDLParamsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateOnlineDDLParamsResponse) GetBody() *UpdateOnlineDDLParamsResponseBody {
	return s.Body
}

func (s *UpdateOnlineDDLParamsResponse) SetHeaders(v map[string]*string) *UpdateOnlineDDLParamsResponse {
	s.Headers = v
	return s
}

func (s *UpdateOnlineDDLParamsResponse) SetStatusCode(v int32) *UpdateOnlineDDLParamsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateOnlineDDLParamsResponse) SetBody(v *UpdateOnlineDDLParamsResponseBody) *UpdateOnlineDDLParamsResponse {
	s.Body = v
	return s
}

func (s *UpdateOnlineDDLParamsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
