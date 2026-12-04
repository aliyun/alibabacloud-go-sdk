// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpenBenefits(v bool) *OpenServiceRequest
	GetOpenBenefits() *bool
	SetTenantName(v string) *OpenServiceRequest
	GetTenantName() *string
}

type OpenServiceRequest struct {
	// 必填 JSON 布尔值。false 只验证本次调用，成功返回 TEST_OK；true 提交服务开通申请。
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	OpenBenefits *bool `json:"openBenefits,omitempty" xml:"openBenefits,omitempty"`
	// 仅无 X-GW 请求头的阿里云主账号自助开通和探测可传。须为非空白字符串，原始长度最多 128 个 UTF-16 代码单元，不能包含控制字符；保存时去除首尾普通空格。医疗首次建户省略时使用“医疗 Agent ”加主账号 UID。已有自助租户或重复开通沿用已有名称；探测仅校验。携带 X-GW 签名的旧版请求传此字段会返回 HTTP 400。
	//
	// example:
	//
	// 示例医疗
	TenantName *string `json:"tenantName,omitempty" xml:"tenantName,omitempty"`
}

func (s OpenServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s OpenServiceRequest) GoString() string {
	return s.String()
}

func (s *OpenServiceRequest) GetOpenBenefits() *bool {
	return s.OpenBenefits
}

func (s *OpenServiceRequest) GetTenantName() *string {
	return s.TenantName
}

func (s *OpenServiceRequest) SetOpenBenefits(v bool) *OpenServiceRequest {
	s.OpenBenefits = &v
	return s
}

func (s *OpenServiceRequest) SetTenantName(v string) *OpenServiceRequest {
	s.TenantName = &v
	return s
}

func (s *OpenServiceRequest) Validate() error {
	return dara.Validate(s)
}
