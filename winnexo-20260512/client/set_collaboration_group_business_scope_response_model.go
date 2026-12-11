// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCollaborationGroupBusinessScopeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetCollaborationGroupBusinessScopeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetCollaborationGroupBusinessScopeResponse
	GetStatusCode() *int32
	SetBody(v *SetCollaborationGroupBusinessScopeResponseBody) *SetCollaborationGroupBusinessScopeResponse
	GetBody() *SetCollaborationGroupBusinessScopeResponseBody
}

type SetCollaborationGroupBusinessScopeResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetCollaborationGroupBusinessScopeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetCollaborationGroupBusinessScopeResponse) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeResponse) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetCollaborationGroupBusinessScopeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetCollaborationGroupBusinessScopeResponse) GetBody() *SetCollaborationGroupBusinessScopeResponseBody {
	return s.Body
}

func (s *SetCollaborationGroupBusinessScopeResponse) SetHeaders(v map[string]*string) *SetCollaborationGroupBusinessScopeResponse {
	s.Headers = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponse) SetStatusCode(v int32) *SetCollaborationGroupBusinessScopeResponse {
	s.StatusCode = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponse) SetBody(v *SetCollaborationGroupBusinessScopeResponseBody) *SetCollaborationGroupBusinessScopeResponse {
	s.Body = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
