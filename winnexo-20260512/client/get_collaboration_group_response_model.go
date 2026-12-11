// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCollaborationGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCollaborationGroupResponse
	GetStatusCode() *int32
	SetBody(v *GetCollaborationGroupResponseBody) *GetCollaborationGroupResponse
	GetBody() *GetCollaborationGroupResponseBody
}

type GetCollaborationGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCollaborationGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCollaborationGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupResponse) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCollaborationGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCollaborationGroupResponse) GetBody() *GetCollaborationGroupResponseBody {
	return s.Body
}

func (s *GetCollaborationGroupResponse) SetHeaders(v map[string]*string) *GetCollaborationGroupResponse {
	s.Headers = v
	return s
}

func (s *GetCollaborationGroupResponse) SetStatusCode(v int32) *GetCollaborationGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCollaborationGroupResponse) SetBody(v *GetCollaborationGroupResponseBody) *GetCollaborationGroupResponse {
	s.Body = v
	return s
}

func (s *GetCollaborationGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
