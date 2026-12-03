// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveWaIdsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveWaIdsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveWaIdsResponse
	GetStatusCode() *int32
	SetBody(v *RemoveWaIdsResponseBody) *RemoveWaIdsResponse
	GetBody() *RemoveWaIdsResponseBody
}

type RemoveWaIdsResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveWaIdsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveWaIdsResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveWaIdsResponse) GoString() string {
	return s.String()
}

func (s *RemoveWaIdsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveWaIdsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveWaIdsResponse) GetBody() *RemoveWaIdsResponseBody {
	return s.Body
}

func (s *RemoveWaIdsResponse) SetHeaders(v map[string]*string) *RemoveWaIdsResponse {
	s.Headers = v
	return s
}

func (s *RemoveWaIdsResponse) SetStatusCode(v int32) *RemoveWaIdsResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveWaIdsResponse) SetBody(v *RemoveWaIdsResponseBody) *RemoveWaIdsResponse {
	s.Body = v
	return s
}

func (s *RemoveWaIdsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
