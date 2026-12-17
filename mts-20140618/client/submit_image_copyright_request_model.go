// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitImageCopyrightRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *SubmitImageCopyrightRequest
	GetMessage() *string
	SetOutput(v string) *SubmitImageCopyrightRequest
	GetOutput() *string
	SetParams(v string) *SubmitImageCopyrightRequest
	GetParams() *string
}

type SubmitImageCopyrightRequest struct {
	// The watermark information.
	//
	// This parameter is required.
	//
	// example:
	//
	// T-Head Semiconductor
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The OSS output path for the watermarked image.
	//
	// > The region of the OSS bucket must be the same as the region of MPS.
	//
	// example:
	//
	// {"Bucket":"abc-test","Location":"oss-cn-shanghai","Object":"out.jpeg"}
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The watermark parameters. Metric description:
	//
	// - width: the width of the output image.
	//
	// - height: the height of the output image.
	//
	// - afa: the transparent value of the watermark image. Valid values: 0 to 255.
	//
	// - type: the watermark type. Valid values: 0 (Algorithm 0, applicable to game rendering) and 1 (Algorithm 1, applicable to general app rendering).
	//
	// - version: the watermark version. Only 0 is supported.
	//
	// example:
	//
	// {"width":2999, "height":2999, "afa": 3, "type":1, "version":0}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
}

func (s SubmitImageCopyrightRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitImageCopyrightRequest) GoString() string {
	return s.String()
}

func (s *SubmitImageCopyrightRequest) GetMessage() *string {
	return s.Message
}

func (s *SubmitImageCopyrightRequest) GetOutput() *string {
	return s.Output
}

func (s *SubmitImageCopyrightRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitImageCopyrightRequest) SetMessage(v string) *SubmitImageCopyrightRequest {
	s.Message = &v
	return s
}

func (s *SubmitImageCopyrightRequest) SetOutput(v string) *SubmitImageCopyrightRequest {
	s.Output = &v
	return s
}

func (s *SubmitImageCopyrightRequest) SetParams(v string) *SubmitImageCopyrightRequest {
	s.Params = &v
	return s
}

func (s *SubmitImageCopyrightRequest) Validate() error {
	return dara.Validate(s)
}
