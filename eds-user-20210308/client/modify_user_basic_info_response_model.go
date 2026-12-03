// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserBasicInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyUserBasicInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyUserBasicInfoResponse
	GetStatusCode() *int32
	SetBody(v *ModifyUserBasicInfoResponseBody) *ModifyUserBasicInfoResponse
	GetBody() *ModifyUserBasicInfoResponseBody
}

type ModifyUserBasicInfoResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyUserBasicInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyUserBasicInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserBasicInfoResponse) GoString() string {
	return s.String()
}

func (s *ModifyUserBasicInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyUserBasicInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyUserBasicInfoResponse) GetBody() *ModifyUserBasicInfoResponseBody {
	return s.Body
}

func (s *ModifyUserBasicInfoResponse) SetHeaders(v map[string]*string) *ModifyUserBasicInfoResponse {
	s.Headers = v
	return s
}

func (s *ModifyUserBasicInfoResponse) SetStatusCode(v int32) *ModifyUserBasicInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyUserBasicInfoResponse) SetBody(v *ModifyUserBasicInfoResponseBody) *ModifyUserBasicInfoResponse {
	s.Body = v
	return s
}

func (s *ModifyUserBasicInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
