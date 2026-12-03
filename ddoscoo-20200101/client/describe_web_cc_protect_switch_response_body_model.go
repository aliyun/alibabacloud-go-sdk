// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebCcProtectSwitchResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetProtectSwitchList(v []*DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) *DescribeWebCcProtectSwitchResponseBody
	GetProtectSwitchList() []*DescribeWebCcProtectSwitchResponseBodyProtectSwitchList
	SetRequestId(v string) *DescribeWebCcProtectSwitchResponseBody
	GetRequestId() *string
}

type DescribeWebCcProtectSwitchResponseBody struct {
	// The enabling status of each protection feature for the website services.
	ProtectSwitchList []*DescribeWebCcProtectSwitchResponseBodyProtectSwitchList `json:"ProtectSwitchList,omitempty" xml:"ProtectSwitchList,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// 3ADD9EED-CA4B-488C-BC82-01B0B899363D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeWebCcProtectSwitchResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebCcProtectSwitchResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeWebCcProtectSwitchResponseBody) GetProtectSwitchList() []*DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	return s.ProtectSwitchList
}

func (s *DescribeWebCcProtectSwitchResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeWebCcProtectSwitchResponseBody) SetProtectSwitchList(v []*DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) *DescribeWebCcProtectSwitchResponseBody {
	s.ProtectSwitchList = v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBody) SetRequestId(v string) *DescribeWebCcProtectSwitchResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBody) Validate() error {
	if s.ProtectSwitchList != nil {
		for _, item := range s.ProtectSwitchList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeWebCcProtectSwitchResponseBodyProtectSwitchList struct {
	// The mode of the AI intelligent protection feature. Valid values:
	//
	// - **watch**: Warning mode.
	//
	// - **defense**: Defense mode.
	//
	// example:
	//
	// defense
	AiMode *string `json:"AiMode,omitempty" xml:"AiMode,omitempty"`
	// The enabling status of the AI intelligent protection feature. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	AiRuleEnable *int32 `json:"AiRuleEnable,omitempty" xml:"AiRuleEnable,omitempty"`
	// The level of the AI intelligent protection feature. Valid values:
	//
	// - **level30**: Loose.
	//
	// - **level60**: Normal.
	//
	// - **level90**: Strict.
	//
	// example:
	//
	// level60
	AiTemplate *string `json:"AiTemplate,omitempty" xml:"AiTemplate,omitempty"`
	// The enabling status of the blacklists and whitelists feature for the domain name. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	BlackWhiteListEnable *int32 `json:"BlackWhiteListEnable,omitempty" xml:"BlackWhiteListEnable,omitempty"`
	// The enabling status of the custom Frequency Control feature. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 0
	CcCustomRuleEnable *int32 `json:"CcCustomRuleEnable,omitempty" xml:"CcCustomRuleEnable,omitempty"`
	// The enabling status of the Frequency Control feature. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	CcEnable *int32 `json:"CcEnable,omitempty" xml:"CcEnable,omitempty"`
	// The enabling status of the custom and accurate HTTP flood mitigation features. Valid values:
	//
	// - **open**: Enabled.
	//
	// - **close**: Disabled.
	//
	// example:
	//
	// close
	CcGlobalSwitch *string `json:"CcGlobalSwitch,omitempty" xml:"CcGlobalSwitch,omitempty"`
	// The mode of the Frequency Control feature. Valid values:
	//
	// - **default**: Normal.
	//
	// - **gf_under_attack**: Emergency.
	//
	// - **gf_sos_verify**: Strict.
	//
	// - **gf_sos_enhance**: Extremely Strict.
	//
	// example:
	//
	// default
	CcTemplate *string `json:"CcTemplate,omitempty" xml:"CcTemplate,omitempty"`
	// The domain name of the website.
	//
	// example:
	//
	// www.aliyun.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The enabling status of the Accurate Access Control feature. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 0
	PreciseRuleEnable *int32 `json:"PreciseRuleEnable,omitempty" xml:"PreciseRuleEnable,omitempty"`
	// The enabling status of the Location Blacklist feature for the domain name. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 0
	RegionBlockEnable *int32 `json:"RegionBlockEnable,omitempty" xml:"RegionBlockEnable,omitempty"`
}

func (s DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GoString() string {
	return s.String()
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetAiMode() *string {
	return s.AiMode
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetAiRuleEnable() *int32 {
	return s.AiRuleEnable
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetAiTemplate() *string {
	return s.AiTemplate
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetBlackWhiteListEnable() *int32 {
	return s.BlackWhiteListEnable
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetCcCustomRuleEnable() *int32 {
	return s.CcCustomRuleEnable
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetCcEnable() *int32 {
	return s.CcEnable
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetCcGlobalSwitch() *string {
	return s.CcGlobalSwitch
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetCcTemplate() *string {
	return s.CcTemplate
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetDomain() *string {
	return s.Domain
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetPreciseRuleEnable() *int32 {
	return s.PreciseRuleEnable
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) GetRegionBlockEnable() *int32 {
	return s.RegionBlockEnable
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetAiMode(v string) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.AiMode = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetAiRuleEnable(v int32) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.AiRuleEnable = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetAiTemplate(v string) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.AiTemplate = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetBlackWhiteListEnable(v int32) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.BlackWhiteListEnable = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetCcCustomRuleEnable(v int32) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.CcCustomRuleEnable = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetCcEnable(v int32) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.CcEnable = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetCcGlobalSwitch(v string) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.CcGlobalSwitch = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetCcTemplate(v string) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.CcTemplate = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetDomain(v string) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.Domain = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetPreciseRuleEnable(v int32) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.PreciseRuleEnable = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) SetRegionBlockEnable(v int32) *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList {
	s.RegionBlockEnable = &v
	return s
}

func (s *DescribeWebCcProtectSwitchResponseBodyProtectSwitchList) Validate() error {
	return dara.Validate(s)
}
