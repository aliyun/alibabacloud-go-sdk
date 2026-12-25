// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestartFileSharesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RestartFileSharesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RestartFileSharesResponse
	GetStatusCode() *int32
	SetBody(v *RestartFileSharesResponseBody) *RestartFileSharesResponse
	GetBody() *RestartFileSharesResponseBody
}

type RestartFileSharesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RestartFileSharesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RestartFileSharesResponse) String() string {
	return dara.Prettify(s)
}

func (s RestartFileSharesResponse) GoString() string {
	return s.String()
}

func (s *RestartFileSharesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RestartFileSharesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RestartFileSharesResponse) GetBody() *RestartFileSharesResponseBody {
	return s.Body
}

func (s *RestartFileSharesResponse) SetHeaders(v map[string]*string) *RestartFileSharesResponse {
	s.Headers = v
	return s
}

func (s *RestartFileSharesResponse) SetStatusCode(v int32) *RestartFileSharesResponse {
	s.StatusCode = &v
	return s
}

func (s *RestartFileSharesResponse) SetBody(v *RestartFileSharesResponseBody) *RestartFileSharesResponse {
	s.Body = v
	return s
}

func (s *RestartFileSharesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
