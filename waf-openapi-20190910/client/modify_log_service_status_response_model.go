// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogServiceStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyLogServiceStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyLogServiceStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyLogServiceStatusResponseBody) *ModifyLogServiceStatusResponse
	GetBody() *ModifyLogServiceStatusResponseBody
}

type ModifyLogServiceStatusResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyLogServiceStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyLogServiceStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogServiceStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyLogServiceStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyLogServiceStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyLogServiceStatusResponse) GetBody() *ModifyLogServiceStatusResponseBody {
	return s.Body
}

func (s *ModifyLogServiceStatusResponse) SetHeaders(v map[string]*string) *ModifyLogServiceStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyLogServiceStatusResponse) SetStatusCode(v int32) *ModifyLogServiceStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyLogServiceStatusResponse) SetBody(v *ModifyLogServiceStatusResponseBody) *ModifyLogServiceStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyLogServiceStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
