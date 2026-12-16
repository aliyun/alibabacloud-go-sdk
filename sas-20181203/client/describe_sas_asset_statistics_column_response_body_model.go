// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasAssetStatisticsColumnResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeSasAssetStatisticsColumnResponseBody
	GetRequestId() *string
	SetStatisticsColumn(v string) *DescribeSasAssetStatisticsColumnResponseBody
	GetStatisticsColumn() *string
}

type DescribeSasAssetStatisticsColumnResponseBody struct {
	// Zhu Meng
	//
	// example:
	//
	// FA04081D-25A1-486C-822A-61108E85B3BD
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Queries asset details based on the displayed columns on the Server(s) tab. The detailed information includes the server information, tag, VPC, operating system, and region.
	//
	// example:
	//
	// ServerInfo,tag,vpc,os,region
	StatisticsColumn *string `json:"StatisticsColumn,omitempty" xml:"StatisticsColumn,omitempty"`
}

func (s DescribeSasAssetStatisticsColumnResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAssetStatisticsColumnResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSasAssetStatisticsColumnResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSasAssetStatisticsColumnResponseBody) GetStatisticsColumn() *string {
	return s.StatisticsColumn
}

func (s *DescribeSasAssetStatisticsColumnResponseBody) SetRequestId(v string) *DescribeSasAssetStatisticsColumnResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSasAssetStatisticsColumnResponseBody) SetStatisticsColumn(v string) *DescribeSasAssetStatisticsColumnResponseBody {
	s.StatisticsColumn = &v
	return s
}

func (s *DescribeSasAssetStatisticsColumnResponseBody) Validate() error {
	return dara.Validate(s)
}
