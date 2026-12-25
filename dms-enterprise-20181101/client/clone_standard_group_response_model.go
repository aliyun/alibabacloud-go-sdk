// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneStandardGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CloneStandardGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CloneStandardGroupResponse
	GetStatusCode() *int32
	SetBody(v *CloneStandardGroupResponseBody) *CloneStandardGroupResponse
	GetBody() *CloneStandardGroupResponseBody
}

type CloneStandardGroupResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CloneStandardGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CloneStandardGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s CloneStandardGroupResponse) GoString() string {
	return s.String()
}

func (s *CloneStandardGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CloneStandardGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CloneStandardGroupResponse) GetBody() *CloneStandardGroupResponseBody {
	return s.Body
}

func (s *CloneStandardGroupResponse) SetHeaders(v map[string]*string) *CloneStandardGroupResponse {
	s.Headers = v
	return s
}

func (s *CloneStandardGroupResponse) SetStatusCode(v int32) *CloneStandardGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *CloneStandardGroupResponse) SetBody(v *CloneStandardGroupResponseBody) *CloneStandardGroupResponse {
	s.Body = v
	return s
}

func (s *CloneStandardGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
