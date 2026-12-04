// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyAutoClusterResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ApplyAutoClusterResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ApplyAutoClusterResponse
	GetStatusCode() *int32
	SetBody(v *ApplyAutoClusterResponseBody) *ApplyAutoClusterResponse
	GetBody() *ApplyAutoClusterResponseBody
}

type ApplyAutoClusterResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ApplyAutoClusterResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ApplyAutoClusterResponse) String() string {
	return dara.Prettify(s)
}

func (s ApplyAutoClusterResponse) GoString() string {
	return s.String()
}

func (s *ApplyAutoClusterResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ApplyAutoClusterResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ApplyAutoClusterResponse) GetBody() *ApplyAutoClusterResponseBody {
	return s.Body
}

func (s *ApplyAutoClusterResponse) SetHeaders(v map[string]*string) *ApplyAutoClusterResponse {
	s.Headers = v
	return s
}

func (s *ApplyAutoClusterResponse) SetStatusCode(v int32) *ApplyAutoClusterResponse {
	s.StatusCode = &v
	return s
}

func (s *ApplyAutoClusterResponse) SetBody(v *ApplyAutoClusterResponseBody) *ApplyAutoClusterResponse {
	s.Body = v
	return s
}

func (s *ApplyAutoClusterResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
