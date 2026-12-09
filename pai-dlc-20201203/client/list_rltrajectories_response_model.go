// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLTrajectoriesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListRLTrajectoriesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListRLTrajectoriesResponse
	GetStatusCode() *int32
	SetBody(v *ListRLTrajectoriesResponseBody) *ListRLTrajectoriesResponse
	GetBody() *ListRLTrajectoriesResponseBody
}

type ListRLTrajectoriesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListRLTrajectoriesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListRLTrajectoriesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListRLTrajectoriesResponse) GoString() string {
	return s.String()
}

func (s *ListRLTrajectoriesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListRLTrajectoriesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListRLTrajectoriesResponse) GetBody() *ListRLTrajectoriesResponseBody {
	return s.Body
}

func (s *ListRLTrajectoriesResponse) SetHeaders(v map[string]*string) *ListRLTrajectoriesResponse {
	s.Headers = v
	return s
}

func (s *ListRLTrajectoriesResponse) SetStatusCode(v int32) *ListRLTrajectoriesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListRLTrajectoriesResponse) SetBody(v *ListRLTrajectoriesResponseBody) *ListRLTrajectoriesResponse {
	s.Body = v
	return s
}

func (s *ListRLTrajectoriesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
