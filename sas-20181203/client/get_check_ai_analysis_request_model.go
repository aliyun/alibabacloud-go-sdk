// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCheckAiAnalysisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *GetCheckAiAnalysisRequest
	GetCheckId() *int64
	SetTypes(v []*string) *GetCheckAiAnalysisRequest
	GetTypes() []*string
}

type GetCheckAiAnalysisRequest struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckItemWarningSummary](~~ListCheckItemWarningSummary~~) operation to obtain this parameter. This parameter is not required when Types includes only recommendation.
	//
	// example:
	//
	// 76
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The list of analysis types. If this parameter is not specified or is left empty, all types are returned.
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
}

func (s GetCheckAiAnalysisRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCheckAiAnalysisRequest) GoString() string {
	return s.String()
}

func (s *GetCheckAiAnalysisRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *GetCheckAiAnalysisRequest) GetTypes() []*string {
	return s.Types
}

func (s *GetCheckAiAnalysisRequest) SetCheckId(v int64) *GetCheckAiAnalysisRequest {
	s.CheckId = &v
	return s
}

func (s *GetCheckAiAnalysisRequest) SetTypes(v []*string) *GetCheckAiAnalysisRequest {
	s.Types = v
	return s
}

func (s *GetCheckAiAnalysisRequest) Validate() error {
	return dara.Validate(s)
}
