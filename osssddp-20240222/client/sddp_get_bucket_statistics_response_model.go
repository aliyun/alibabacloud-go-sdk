// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetBucketStatisticsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpGetBucketStatisticsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpGetBucketStatisticsResponse
	GetStatusCode() *int32
	SetBody(v *SddpGetBucketStatisticsResponseBody) *SddpGetBucketStatisticsResponse
	GetBody() *SddpGetBucketStatisticsResponseBody
}

type SddpGetBucketStatisticsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpGetBucketStatisticsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpGetBucketStatisticsResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsResponse) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpGetBucketStatisticsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpGetBucketStatisticsResponse) GetBody() *SddpGetBucketStatisticsResponseBody {
	return s.Body
}

func (s *SddpGetBucketStatisticsResponse) SetHeaders(v map[string]*string) *SddpGetBucketStatisticsResponse {
	s.Headers = v
	return s
}

func (s *SddpGetBucketStatisticsResponse) SetStatusCode(v int32) *SddpGetBucketStatisticsResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpGetBucketStatisticsResponse) SetBody(v *SddpGetBucketStatisticsResponseBody) *SddpGetBucketStatisticsResponse {
	s.Body = v
	return s
}

func (s *SddpGetBucketStatisticsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
