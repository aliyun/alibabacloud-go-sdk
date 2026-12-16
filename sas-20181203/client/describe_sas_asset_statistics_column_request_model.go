// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasAssetStatisticsColumnRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSourceIp(v string) *DescribeSasAssetStatisticsColumnRequest
	GetSourceIp() *string
}

type DescribeSasAssetStatisticsColumnRequest struct {
	// ```
	//
	// http(s)://[Endpoint]/?Action=DescribeSasAssetStatisticsColumn
	//
	// &<Common request parameters>
	//
	// ```
	//
	// example:
	//
	// 1.2.3.4
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeSasAssetStatisticsColumnRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAssetStatisticsColumnRequest) GoString() string {
	return s.String()
}

func (s *DescribeSasAssetStatisticsColumnRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSasAssetStatisticsColumnRequest) SetSourceIp(v string) *DescribeSasAssetStatisticsColumnRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSasAssetStatisticsColumnRequest) Validate() error {
	return dara.Validate(s)
}
