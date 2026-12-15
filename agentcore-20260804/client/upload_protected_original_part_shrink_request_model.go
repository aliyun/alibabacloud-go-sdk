// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalPartShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UploadProtectedOriginalPartShrinkRequest
	GetBodyShrink() *string
}

type UploadProtectedOriginalPartShrinkRequest struct {
	// 每片 4 MiB，末片可小于 4 MiB。同一资产 ID 和文件校验值可以乱序上传和重试。
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadProtectedOriginalPartShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartShrinkRequest) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UploadProtectedOriginalPartShrinkRequest) SetBodyShrink(v string) *UploadProtectedOriginalPartShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UploadProtectedOriginalPartShrinkRequest) Validate() error {
	return dara.Validate(s)
}
