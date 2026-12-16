// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyRdGlobalConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyRdGlobalConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyRdGlobalConfigResponse
	GetStatusCode() *int32
	SetBody(v *ModifyRdGlobalConfigResponseBody) *ModifyRdGlobalConfigResponse
	GetBody() *ModifyRdGlobalConfigResponseBody
}

type ModifyRdGlobalConfigResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyRdGlobalConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyRdGlobalConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyRdGlobalConfigResponse) GoString() string {
	return s.String()
}

func (s *ModifyRdGlobalConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyRdGlobalConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyRdGlobalConfigResponse) GetBody() *ModifyRdGlobalConfigResponseBody {
	return s.Body
}

func (s *ModifyRdGlobalConfigResponse) SetHeaders(v map[string]*string) *ModifyRdGlobalConfigResponse {
	s.Headers = v
	return s
}

func (s *ModifyRdGlobalConfigResponse) SetStatusCode(v int32) *ModifyRdGlobalConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyRdGlobalConfigResponse) SetBody(v *ModifyRdGlobalConfigResponseBody) *ModifyRdGlobalConfigResponse {
	s.Body = v
	return s
}

func (s *ModifyRdGlobalConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
