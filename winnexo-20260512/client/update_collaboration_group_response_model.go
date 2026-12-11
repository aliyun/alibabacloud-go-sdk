// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateCollaborationGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateCollaborationGroupResponse
	GetStatusCode() *int32
	SetBody(v *UpdateCollaborationGroupResponseBody) *UpdateCollaborationGroupResponse
	GetBody() *UpdateCollaborationGroupResponseBody
}

type UpdateCollaborationGroupResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateCollaborationGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateCollaborationGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupResponse) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateCollaborationGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateCollaborationGroupResponse) GetBody() *UpdateCollaborationGroupResponseBody {
	return s.Body
}

func (s *UpdateCollaborationGroupResponse) SetHeaders(v map[string]*string) *UpdateCollaborationGroupResponse {
	s.Headers = v
	return s
}

func (s *UpdateCollaborationGroupResponse) SetStatusCode(v int32) *UpdateCollaborationGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateCollaborationGroupResponse) SetBody(v *UpdateCollaborationGroupResponseBody) *UpdateCollaborationGroupResponse {
	s.Body = v
	return s
}

func (s *UpdateCollaborationGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
