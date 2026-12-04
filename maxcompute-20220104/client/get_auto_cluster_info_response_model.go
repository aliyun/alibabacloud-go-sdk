// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoClusterInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoClusterInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoClusterInfoResponseBody) *GetAutoClusterInfoResponse
	GetBody() *GetAutoClusterInfoResponseBody
}

type GetAutoClusterInfoResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoClusterInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoClusterInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterInfoResponse) GoString() string {
	return s.String()
}

func (s *GetAutoClusterInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoClusterInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoClusterInfoResponse) GetBody() *GetAutoClusterInfoResponseBody {
	return s.Body
}

func (s *GetAutoClusterInfoResponse) SetHeaders(v map[string]*string) *GetAutoClusterInfoResponse {
	s.Headers = v
	return s
}

func (s *GetAutoClusterInfoResponse) SetStatusCode(v int32) *GetAutoClusterInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoClusterInfoResponse) SetBody(v *GetAutoClusterInfoResponseBody) *GetAutoClusterInfoResponse {
	s.Body = v
	return s
}

func (s *GetAutoClusterInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
