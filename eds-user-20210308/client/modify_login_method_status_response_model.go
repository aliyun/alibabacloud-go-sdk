// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLoginMethodStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyLoginMethodStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyLoginMethodStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyLoginMethodStatusResponseBody) *ModifyLoginMethodStatusResponse
	GetBody() *ModifyLoginMethodStatusResponseBody
}

type ModifyLoginMethodStatusResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyLoginMethodStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyLoginMethodStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyLoginMethodStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyLoginMethodStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyLoginMethodStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyLoginMethodStatusResponse) GetBody() *ModifyLoginMethodStatusResponseBody {
	return s.Body
}

func (s *ModifyLoginMethodStatusResponse) SetHeaders(v map[string]*string) *ModifyLoginMethodStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyLoginMethodStatusResponse) SetStatusCode(v int32) *ModifyLoginMethodStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyLoginMethodStatusResponse) SetBody(v *ModifyLoginMethodStatusResponseBody) *ModifyLoginMethodStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyLoginMethodStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
