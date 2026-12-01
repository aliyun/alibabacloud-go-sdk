// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetContentAnalyzeConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuto(v bool) *SetContentAnalyzeConfigRequest
	GetAuto() *bool
	SetSaveType(v string) *SetContentAnalyzeConfigRequest
	GetSaveType() *string
	SetTemplateId(v string) *SetContentAnalyzeConfigRequest
	GetTemplateId() *string
}

type SetContentAnalyzeConfigRequest struct {
	// Specifies whether to automatically initiate intelligent content analysis after media asset registration is complete.
	//
	// Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled. Default value: false.
	//
	// example:
	//
	// true
	Auto *bool `json:"Auto,omitempty" xml:"Auto,omitempty"`
	// The type of library to which analysis results are saved. This parameter can be configured only when Auto is set to true. Default value: empty.
	//
	// - TEXT: label
	//
	// - FACE: face
	//
	// - DNA: similar image
	//
	// Multiple values are supported. Separate multiple values with commas (,). If this field is empty, the results of intelligent content analysis are not saved to any search library by default, and no content search of any form can be performed subsequently.
	//
	// example:
	//
	// TEXT,FACE
	SaveType *string `json:"SaveType,omitempty" xml:"SaveType,omitempty"`
	// The ID of the intelligent content analysis template. Each template includes the following AI analysis features:
	//
	// - S00000101-100040: optical character recognition (OCR)
	//
	// - S00000101-100060: video classification + face recognition
	//
	// - S00000101-100070: OCR + video classification + face recognition
	//
	// example:
	//
	// S00000101-100070
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s SetContentAnalyzeConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s SetContentAnalyzeConfigRequest) GoString() string {
	return s.String()
}

func (s *SetContentAnalyzeConfigRequest) GetAuto() *bool {
	return s.Auto
}

func (s *SetContentAnalyzeConfigRequest) GetSaveType() *string {
	return s.SaveType
}

func (s *SetContentAnalyzeConfigRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SetContentAnalyzeConfigRequest) SetAuto(v bool) *SetContentAnalyzeConfigRequest {
	s.Auto = &v
	return s
}

func (s *SetContentAnalyzeConfigRequest) SetSaveType(v string) *SetContentAnalyzeConfigRequest {
	s.SaveType = &v
	return s
}

func (s *SetContentAnalyzeConfigRequest) SetTemplateId(v string) *SetContentAnalyzeConfigRequest {
	s.TemplateId = &v
	return s
}

func (s *SetContentAnalyzeConfigRequest) Validate() error {
	return dara.Validate(s)
}
