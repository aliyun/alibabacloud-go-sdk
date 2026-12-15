// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAnalyzerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *DeleteAnalyzerRequest
	GetAnalyzerName() *string
}

type DeleteAnalyzerRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// testAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
}

func (s DeleteAnalyzerRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAnalyzerRequest) GoString() string {
	return s.String()
}

func (s *DeleteAnalyzerRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *DeleteAnalyzerRequest) SetAnalyzerName(v string) *DeleteAnalyzerRequest {
	s.AnalyzerName = &v
	return s
}

func (s *DeleteAnalyzerRequest) Validate() error {
	return dara.Validate(s)
}
