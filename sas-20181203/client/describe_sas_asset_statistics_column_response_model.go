// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasAssetStatisticsColumnResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSasAssetStatisticsColumnResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSasAssetStatisticsColumnResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSasAssetStatisticsColumnResponseBody) *DescribeSasAssetStatisticsColumnResponse
	GetBody() *DescribeSasAssetStatisticsColumnResponseBody
}

type DescribeSasAssetStatisticsColumnResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSasAssetStatisticsColumnResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSasAssetStatisticsColumnResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAssetStatisticsColumnResponse) GoString() string {
	return s.String()
}

func (s *DescribeSasAssetStatisticsColumnResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSasAssetStatisticsColumnResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSasAssetStatisticsColumnResponse) GetBody() *DescribeSasAssetStatisticsColumnResponseBody {
	return s.Body
}

func (s *DescribeSasAssetStatisticsColumnResponse) SetHeaders(v map[string]*string) *DescribeSasAssetStatisticsColumnResponse {
	s.Headers = v
	return s
}

func (s *DescribeSasAssetStatisticsColumnResponse) SetStatusCode(v int32) *DescribeSasAssetStatisticsColumnResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSasAssetStatisticsColumnResponse) SetBody(v *DescribeSasAssetStatisticsColumnResponseBody) *DescribeSasAssetStatisticsColumnResponse {
	s.Body = v
	return s
}

func (s *DescribeSasAssetStatisticsColumnResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
