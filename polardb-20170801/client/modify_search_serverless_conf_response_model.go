// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySearchServerlessConfResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifySearchServerlessConfResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifySearchServerlessConfResponse
	GetStatusCode() *int32
	SetBody(v *ModifySearchServerlessConfResponseBody) *ModifySearchServerlessConfResponse
	GetBody() *ModifySearchServerlessConfResponseBody
}

type ModifySearchServerlessConfResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifySearchServerlessConfResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifySearchServerlessConfResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifySearchServerlessConfResponse) GoString() string {
	return s.String()
}

func (s *ModifySearchServerlessConfResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifySearchServerlessConfResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifySearchServerlessConfResponse) GetBody() *ModifySearchServerlessConfResponseBody {
	return s.Body
}

func (s *ModifySearchServerlessConfResponse) SetHeaders(v map[string]*string) *ModifySearchServerlessConfResponse {
	s.Headers = v
	return s
}

func (s *ModifySearchServerlessConfResponse) SetStatusCode(v int32) *ModifySearchServerlessConfResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifySearchServerlessConfResponse) SetBody(v *ModifySearchServerlessConfResponseBody) *ModifySearchServerlessConfResponse {
	s.Body = v
	return s
}

func (s *ModifySearchServerlessConfResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
