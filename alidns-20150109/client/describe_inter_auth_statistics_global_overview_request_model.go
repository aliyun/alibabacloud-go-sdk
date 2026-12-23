// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInterAuthStatisticsGlobalOverviewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest
	GetAcceptLanguage() *string
	SetClientToken(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest
	GetClientToken() *string
	SetOverviewPeriod(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest
	GetOverviewPeriod() *string
	SetServerRegion(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest
	GetServerRegion() *string
}

type DescribeInterAuthStatisticsGlobalOverviewRequest struct {
	// Sets the language of the returned zone names. Valid values:
	//
	// 	- **zh-CN**: Chinese.
	//
	// 	- **en-US*	- (default): English.
	//
	// example:
	//
	// en-US
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// Ensures the idempotence of the request. You can generate a parameter value from your client to ensure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// 23445411234395894586....
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The statistical period.
	//
	// example:
	//
	// DAY
	OverviewPeriod *string `json:"OverviewPeriod,omitempty" xml:"OverviewPeriod,omitempty"`
	// The service region.
	//
	// example:
	//
	// cn-beijing
	ServerRegion *string `json:"ServerRegion,omitempty" xml:"ServerRegion,omitempty"`
}

func (s DescribeInterAuthStatisticsGlobalOverviewRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInterAuthStatisticsGlobalOverviewRequest) GoString() string {
	return s.String()
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) GetOverviewPeriod() *string {
	return s.OverviewPeriod
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) GetServerRegion() *string {
	return s.ServerRegion
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) SetAcceptLanguage(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) SetClientToken(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest {
	s.ClientToken = &v
	return s
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) SetOverviewPeriod(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest {
	s.OverviewPeriod = &v
	return s
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) SetServerRegion(v string) *DescribeInterAuthStatisticsGlobalOverviewRequest {
	s.ServerRegion = &v
	return s
}

func (s *DescribeInterAuthStatisticsGlobalOverviewRequest) Validate() error {
	return dara.Validate(s)
}
