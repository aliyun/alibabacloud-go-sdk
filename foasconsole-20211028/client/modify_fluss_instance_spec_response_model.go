// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyFlussInstanceSpecResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyFlussInstanceSpecResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyFlussInstanceSpecResponse
	GetStatusCode() *int32
	SetBody(v *ModifyFlussInstanceSpecResponseBody) *ModifyFlussInstanceSpecResponse
	GetBody() *ModifyFlussInstanceSpecResponseBody
}

type ModifyFlussInstanceSpecResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyFlussInstanceSpecResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyFlussInstanceSpecResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyFlussInstanceSpecResponse) GoString() string {
	return s.String()
}

func (s *ModifyFlussInstanceSpecResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyFlussInstanceSpecResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyFlussInstanceSpecResponse) GetBody() *ModifyFlussInstanceSpecResponseBody {
	return s.Body
}

func (s *ModifyFlussInstanceSpecResponse) SetHeaders(v map[string]*string) *ModifyFlussInstanceSpecResponse {
	s.Headers = v
	return s
}

func (s *ModifyFlussInstanceSpecResponse) SetStatusCode(v int32) *ModifyFlussInstanceSpecResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyFlussInstanceSpecResponse) SetBody(v *ModifyFlussInstanceSpecResponseBody) *ModifyFlussInstanceSpecResponse {
	s.Body = v
	return s
}

func (s *ModifyFlussInstanceSpecResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
