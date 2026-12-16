// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAiBomSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizType(v string) *DescribeAiBomSummaryRequest
	GetBizType() *string
	SetEndTime(v int64) *DescribeAiBomSummaryRequest
	GetEndTime() *int64
	SetExtend(v string) *DescribeAiBomSummaryRequest
	GetExtend() *string
	SetLang(v string) *DescribeAiBomSummaryRequest
	GetLang() *string
	SetStartTime(v int64) *DescribeAiBomSummaryRequest
	GetStartTime() *int64
}

type DescribeAiBomSummaryRequest struct {
	// The business type. Valid values:
	//
	// - **ai_bom**: AI-BOM.
	//
	// - **ai_bom_risk**: AI asset risk trend.
	//
	// - **secret_key**: Secret key asset.
	//
	// - **exposure**: Exposed asset. The match is case-insensitive. Invalid values are processed as **ai_bom**.
	//
	// This parameter is required.
	//
	// example:
	//
	// ai_bom
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in milliseconds. This parameter is required when BizType is set to **ai_bom_risk**. The time range between StartTime and this parameter must not exceed 20 data points per day, and you can query data for up to the last 8 days.
	//
	// example:
	//
	// 1657331224669
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The extended parameter. This parameter is required when BizType is set to **secret_key**.
	//
	// example:
	//
	// ecs
	Extend *string `json:"Extend,omitempty" xml:"Extend,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in milliseconds. This parameter is required when BizType is set to **ai_bom_risk**.
	//
	// example:
	//
	// 1657244824669
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeAiBomSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAiBomSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeAiBomSummaryRequest) GetBizType() *string {
	return s.BizType
}

func (s *DescribeAiBomSummaryRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeAiBomSummaryRequest) GetExtend() *string {
	return s.Extend
}

func (s *DescribeAiBomSummaryRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAiBomSummaryRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeAiBomSummaryRequest) SetBizType(v string) *DescribeAiBomSummaryRequest {
	s.BizType = &v
	return s
}

func (s *DescribeAiBomSummaryRequest) SetEndTime(v int64) *DescribeAiBomSummaryRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeAiBomSummaryRequest) SetExtend(v string) *DescribeAiBomSummaryRequest {
	s.Extend = &v
	return s
}

func (s *DescribeAiBomSummaryRequest) SetLang(v string) *DescribeAiBomSummaryRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAiBomSummaryRequest) SetStartTime(v int64) *DescribeAiBomSummaryRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeAiBomSummaryRequest) Validate() error {
	return dara.Validate(s)
}
