// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyModuleConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyModuleConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyModuleConfigResponse
	GetStatusCode() *int32
	SetBody(v *ModifyModuleConfigResponseBody) *ModifyModuleConfigResponse
	GetBody() *ModifyModuleConfigResponseBody
}

type ModifyModuleConfigResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyModuleConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyModuleConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyModuleConfigResponse) GoString() string {
	return s.String()
}

func (s *ModifyModuleConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyModuleConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyModuleConfigResponse) GetBody() *ModifyModuleConfigResponseBody {
	return s.Body
}

func (s *ModifyModuleConfigResponse) SetHeaders(v map[string]*string) *ModifyModuleConfigResponse {
	s.Headers = v
	return s
}

func (s *ModifyModuleConfigResponse) SetStatusCode(v int32) *ModifyModuleConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyModuleConfigResponse) SetBody(v *ModifyModuleConfigResponseBody) *ModifyModuleConfigResponse {
	s.Body = v
	return s
}

func (s *ModifyModuleConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
