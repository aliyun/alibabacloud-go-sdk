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
	// 登记新资产，或为指定资产创建、复用上传会话。覆盖授权、最近 token 幂等检查、来源版本去重与加工代次分配由管控层原子完成。
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// 可选。提供时须为非空白字符串，最长 128 个字符；仅对该资产最近一次 Begin 保存的 token 幂等，后续 Begin（包括省略 clientToken 的请求）会替换最近请求标识。命中时必须使用相同规范化请求，包括 sourceETag，否则返回幂等冲突。未提供时按新的上传意图处理，不保证跨请求重试幂等；同时未指定 assetId 时每次请求创建新资产。与来源版本去重独立：被后续 Begin 替换的旧 token 再次到来时按新意图处理；覆盖已有资产仍须 overwrite=true，并可在指定稳定 assetId 时按 sourceETag 规则复用当前会话。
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
