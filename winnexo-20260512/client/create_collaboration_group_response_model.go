// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCollaborationGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCollaborationGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCollaborationGroupResponse
	GetStatusCode() *int32
	SetBody(v *CreateCollaborationGroupResponseBody) *CreateCollaborationGroupResponse
	GetBody() *CreateCollaborationGroupResponseBody
}

type CreateCollaborationGroupResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCollaborationGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCollaborationGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCollaborationGroupResponse) GoString() string {
	return s.String()
}

func (s *CreateCollaborationGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCollaborationGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCollaborationGroupResponse) GetBody() *CreateCollaborationGroupResponseBody {
	return s.Body
}

func (s *CreateCollaborationGroupResponse) SetHeaders(v map[string]*string) *CreateCollaborationGroupResponse {
	s.Headers = v
	return s
}

func (s *CreateCollaborationGroupResponse) SetStatusCode(v int32) *CreateCollaborationGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCollaborationGroupResponse) SetBody(v *CreateCollaborationGroupResponseBody) *CreateCollaborationGroupResponse {
	s.Body = v
	return s
}

func (s *CreateCollaborationGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
