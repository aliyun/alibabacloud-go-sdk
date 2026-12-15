// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingsStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GetFindingsStatisticsRequest
	GetAnalyzerName() *string
}

type GetFindingsStatisticsRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
}

func (s GetFindingsStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GetFindingsStatisticsRequest) SetAnalyzerName(v string) *GetFindingsStatisticsRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GetFindingsStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
