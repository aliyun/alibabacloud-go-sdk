// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyIdpStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyIdpStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyIdpStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyIdpStatusResponseBody) *ModifyIdpStatusResponse
	GetBody() *ModifyIdpStatusResponseBody
}

type ModifyIdpStatusResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyIdpStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyIdpStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyIdpStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyIdpStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyIdpStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyIdpStatusResponse) GetBody() *ModifyIdpStatusResponseBody {
	return s.Body
}

func (s *ModifyIdpStatusResponse) SetHeaders(v map[string]*string) *ModifyIdpStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyIdpStatusResponse) SetStatusCode(v int32) *ModifyIdpStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyIdpStatusResponse) SetBody(v *ModifyIdpStatusResponseBody) *ModifyIdpStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyIdpStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
