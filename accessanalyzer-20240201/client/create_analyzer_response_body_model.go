// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAnalyzerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerArn(v string) *CreateAnalyzerResponseBody
	GetAnalyzerArn() *string
	SetRequestId(v string) *CreateAnalyzerResponseBody
	GetRequestId() *string
}

type CreateAnalyzerResponseBody struct {
	// The Alibaba Cloud Resource Name (ARN) of the Analyzer.
	//
	// example:
	//
	// acs:accessanalyzer:cn-hangzhou:123456789012:analyzer/my-analyzer
	AnalyzerArn *string `json:"AnalyzerArn,omitempty" xml:"AnalyzerArn,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D1936189-2F04-56BE-868F-C06A0417E9EB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAnalyzerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAnalyzerResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAnalyzerResponseBody) GetAnalyzerArn() *string {
	return s.AnalyzerArn
}

func (s *CreateAnalyzerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAnalyzerResponseBody) SetAnalyzerArn(v string) *CreateAnalyzerResponseBody {
	s.AnalyzerArn = &v
	return s
}

func (s *CreateAnalyzerResponseBody) SetRequestId(v string) *CreateAnalyzerResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAnalyzerResponseBody) Validate() error {
	return dara.Validate(s)
}
