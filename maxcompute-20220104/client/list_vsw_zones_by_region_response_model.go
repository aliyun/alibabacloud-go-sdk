// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVswZonesByRegionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListVswZonesByRegionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListVswZonesByRegionResponse
	GetStatusCode() *int32
	SetBody(v *ListVswZonesByRegionResponseBody) *ListVswZonesByRegionResponse
	GetBody() *ListVswZonesByRegionResponseBody
}

type ListVswZonesByRegionResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListVswZonesByRegionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListVswZonesByRegionResponse) String() string {
	return dara.Prettify(s)
}

func (s ListVswZonesByRegionResponse) GoString() string {
	return s.String()
}

func (s *ListVswZonesByRegionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListVswZonesByRegionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListVswZonesByRegionResponse) GetBody() *ListVswZonesByRegionResponseBody {
	return s.Body
}

func (s *ListVswZonesByRegionResponse) SetHeaders(v map[string]*string) *ListVswZonesByRegionResponse {
	s.Headers = v
	return s
}

func (s *ListVswZonesByRegionResponse) SetStatusCode(v int32) *ListVswZonesByRegionResponse {
	s.StatusCode = &v
	return s
}

func (s *ListVswZonesByRegionResponse) SetBody(v *ListVswZonesByRegionResponseBody) *ListVswZonesByRegionResponse {
	s.Body = v
	return s
}

func (s *ListVswZonesByRegionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
