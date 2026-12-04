// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossRegionReplicationTrendsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCrossRegionReplicationTrendsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCrossRegionReplicationTrendsResponse
	GetStatusCode() *int32
	SetBody(v *GetCrossRegionReplicationTrendsResponseBody) *GetCrossRegionReplicationTrendsResponse
	GetBody() *GetCrossRegionReplicationTrendsResponseBody
}

type GetCrossRegionReplicationTrendsResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCrossRegionReplicationTrendsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCrossRegionReplicationTrendsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCrossRegionReplicationTrendsResponse) GoString() string {
	return s.String()
}

func (s *GetCrossRegionReplicationTrendsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCrossRegionReplicationTrendsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCrossRegionReplicationTrendsResponse) GetBody() *GetCrossRegionReplicationTrendsResponseBody {
	return s.Body
}

func (s *GetCrossRegionReplicationTrendsResponse) SetHeaders(v map[string]*string) *GetCrossRegionReplicationTrendsResponse {
	s.Headers = v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponse) SetStatusCode(v int32) *GetCrossRegionReplicationTrendsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponse) SetBody(v *GetCrossRegionReplicationTrendsResponseBody) *GetCrossRegionReplicationTrendsResponse {
	s.Body = v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
