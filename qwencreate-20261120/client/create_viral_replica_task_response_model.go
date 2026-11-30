// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateViralReplicaTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateViralReplicaTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateViralReplicaTaskResponse
	GetStatusCode() *int32
	SetBody(v *CreateViralReplicaTaskResponseBody) *CreateViralReplicaTaskResponse
	GetBody() *CreateViralReplicaTaskResponseBody
}

type CreateViralReplicaTaskResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateViralReplicaTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateViralReplicaTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateViralReplicaTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateViralReplicaTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateViralReplicaTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateViralReplicaTaskResponse) GetBody() *CreateViralReplicaTaskResponseBody {
	return s.Body
}

func (s *CreateViralReplicaTaskResponse) SetHeaders(v map[string]*string) *CreateViralReplicaTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateViralReplicaTaskResponse) SetStatusCode(v int32) *CreateViralReplicaTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateViralReplicaTaskResponse) SetBody(v *CreateViralReplicaTaskResponseBody) *CreateViralReplicaTaskResponse {
	s.Body = v
	return s
}

func (s *CreateViralReplicaTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
