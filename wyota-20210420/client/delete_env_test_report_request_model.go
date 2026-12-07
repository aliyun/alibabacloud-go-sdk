// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEnvTestReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMainBizType(v string) *DeleteEnvTestReportRequest
	GetMainBizType() *string
	SetTestId(v string) *DeleteEnvTestReportRequest
	GetTestId() *string
}

type DeleteEnvTestReportRequest struct {
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
	// The ID of the environment survey report.
	//
	// example:
	//
	// 123abc
	TestId *string `json:"TestId,omitempty" xml:"TestId,omitempty"`
}

func (s DeleteEnvTestReportRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteEnvTestReportRequest) GoString() string {
	return s.String()
}

func (s *DeleteEnvTestReportRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *DeleteEnvTestReportRequest) GetTestId() *string {
	return s.TestId
}

func (s *DeleteEnvTestReportRequest) SetMainBizType(v string) *DeleteEnvTestReportRequest {
	s.MainBizType = &v
	return s
}

func (s *DeleteEnvTestReportRequest) SetTestId(v string) *DeleteEnvTestReportRequest {
	s.TestId = &v
	return s
}

func (s *DeleteEnvTestReportRequest) Validate() error {
	return dara.Validate(s)
}
