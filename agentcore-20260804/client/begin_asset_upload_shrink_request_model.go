// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBeginAssetUploadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *BeginAssetUploadShrinkRequest
	GetBodyShrink() *string
	SetClientToken(v string) *BeginAssetUploadShrinkRequest
	GetClientToken() *string
}

type BeginAssetUploadShrinkRequest struct {
	// 新建资产或为已有资产申请上传地址。
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// 可选的幂等标识，最长 128 个字符，不能仅包含空白。仅对该资产最近一次上传请求有效。以相同标识重试时，请保持所有参数一致，否则返回 409。再次发起上传会替换前一次标识。
	//
	// example:
	//
	// asset-upload-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s BeginAssetUploadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadShrinkRequest) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *BeginAssetUploadShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *BeginAssetUploadShrinkRequest) SetBodyShrink(v string) *BeginAssetUploadShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *BeginAssetUploadShrinkRequest) SetClientToken(v string) *BeginAssetUploadShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *BeginAssetUploadShrinkRequest) Validate() error {
	return dara.Validate(s)
}
