// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupBusinessScopeOptionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCollaborationGroupBusinessScopeOptionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCollaborationGroupBusinessScopeOptionsResponse
	GetStatusCode() *int32
	SetBody(v *GetCollaborationGroupBusinessScopeOptionsResponseBody) *GetCollaborationGroupBusinessScopeOptionsResponse
	GetBody() *GetCollaborationGroupBusinessScopeOptionsResponseBody
}

type GetCollaborationGroupBusinessScopeOptionsResponse struct {
	Headers    map[string]*string                                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCollaborationGroupBusinessScopeOptionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponse) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) GetBody() *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	return s.Body
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) SetHeaders(v map[string]*string) *GetCollaborationGroupBusinessScopeOptionsResponse {
	s.Headers = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) SetStatusCode(v int32) *GetCollaborationGroupBusinessScopeOptionsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) SetBody(v *GetCollaborationGroupBusinessScopeOptionsResponseBody) *GetCollaborationGroupBusinessScopeOptionsResponse {
	s.Body = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
