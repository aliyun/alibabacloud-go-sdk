// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentFilesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAgentFilesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAgentFilesResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAgentFilesResponseBody) *DeleteAgentFilesResponse
	GetBody() *DeleteAgentFilesResponseBody
}

type DeleteAgentFilesResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAgentFilesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAgentFilesResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesResponse) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAgentFilesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAgentFilesResponse) GetBody() *DeleteAgentFilesResponseBody {
	return s.Body
}

func (s *DeleteAgentFilesResponse) SetHeaders(v map[string]*string) *DeleteAgentFilesResponse {
	s.Headers = v
	return s
}

func (s *DeleteAgentFilesResponse) SetStatusCode(v int32) *DeleteAgentFilesResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAgentFilesResponse) SetBody(v *DeleteAgentFilesResponseBody) *DeleteAgentFilesResponse {
	s.Body = v
	return s
}

func (s *DeleteAgentFilesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
