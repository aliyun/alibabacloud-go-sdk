// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iManageAgentEntitlementsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ManageAgentEntitlementsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ManageAgentEntitlementsResponse
	GetStatusCode() *int32
	SetBody(v *ManageAgentEntitlementsResponseBody) *ManageAgentEntitlementsResponse
	GetBody() *ManageAgentEntitlementsResponseBody
}

type ManageAgentEntitlementsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ManageAgentEntitlementsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ManageAgentEntitlementsResponse) String() string {
	return dara.Prettify(s)
}

func (s ManageAgentEntitlementsResponse) GoString() string {
	return s.String()
}

func (s *ManageAgentEntitlementsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ManageAgentEntitlementsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ManageAgentEntitlementsResponse) GetBody() *ManageAgentEntitlementsResponseBody {
	return s.Body
}

func (s *ManageAgentEntitlementsResponse) SetHeaders(v map[string]*string) *ManageAgentEntitlementsResponse {
	s.Headers = v
	return s
}

func (s *ManageAgentEntitlementsResponse) SetStatusCode(v int32) *ManageAgentEntitlementsResponse {
	s.StatusCode = &v
	return s
}

func (s *ManageAgentEntitlementsResponse) SetBody(v *ManageAgentEntitlementsResponseBody) *ManageAgentEntitlementsResponse {
	s.Body = v
	return s
}

func (s *ManageAgentEntitlementsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
