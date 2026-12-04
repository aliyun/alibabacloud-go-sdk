// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossRegionReplicationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCrossRegionReplicationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCrossRegionReplicationsResponse
	GetStatusCode() *int32
	SetBody(v *ListCrossRegionReplicationsResponseBody) *ListCrossRegionReplicationsResponse
	GetBody() *ListCrossRegionReplicationsResponseBody
}

type ListCrossRegionReplicationsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCrossRegionReplicationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCrossRegionReplicationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionReplicationsResponse) GoString() string {
	return s.String()
}

func (s *ListCrossRegionReplicationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCrossRegionReplicationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCrossRegionReplicationsResponse) GetBody() *ListCrossRegionReplicationsResponseBody {
	return s.Body
}

func (s *ListCrossRegionReplicationsResponse) SetHeaders(v map[string]*string) *ListCrossRegionReplicationsResponse {
	s.Headers = v
	return s
}

func (s *ListCrossRegionReplicationsResponse) SetStatusCode(v int32) *ListCrossRegionReplicationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCrossRegionReplicationsResponse) SetBody(v *ListCrossRegionReplicationsResponseBody) *ListCrossRegionReplicationsResponse {
	s.Body = v
	return s
}

func (s *ListCrossRegionReplicationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
