// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusClustersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPrometheusClustersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPrometheusClustersResponse
	GetStatusCode() *int32
	SetBody(v *ListPrometheusClustersResponseBody) *ListPrometheusClustersResponse
	GetBody() *ListPrometheusClustersResponseBody
}

type ListPrometheusClustersResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPrometheusClustersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPrometheusClustersResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusClustersResponse) GoString() string {
	return s.String()
}

func (s *ListPrometheusClustersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPrometheusClustersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPrometheusClustersResponse) GetBody() *ListPrometheusClustersResponseBody {
	return s.Body
}

func (s *ListPrometheusClustersResponse) SetHeaders(v map[string]*string) *ListPrometheusClustersResponse {
	s.Headers = v
	return s
}

func (s *ListPrometheusClustersResponse) SetStatusCode(v int32) *ListPrometheusClustersResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPrometheusClustersResponse) SetBody(v *ListPrometheusClustersResponseBody) *ListPrometheusClustersResponse {
	s.Body = v
	return s
}

func (s *ListPrometheusClustersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
