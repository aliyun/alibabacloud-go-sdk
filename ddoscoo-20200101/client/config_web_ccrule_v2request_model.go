// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigWebCCRuleV2Request interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *ConfigWebCCRuleV2Request
	GetDomain() *string
	SetExpires(v int64) *ConfigWebCCRuleV2Request
	GetExpires() *int64
	SetRuleList(v string) *ConfigWebCCRuleV2Request
	GetRuleList() *string
}

type ConfigWebCCRuleV2Request struct {
	// The domain name of the website service.
	//
	// > The domain name must have a traffic forwarding rule configured for website services. You can call [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) to query all domain names.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The validity period of the rule. Unit: seconds. Default value: 0, which indicates that the rule permanently takes effect.
	//
	// example:
	//
	// 0
	Expires *int64 `json:"Expires,omitempty" xml:"Expires,omitempty"`
	// The configuration of the frequency control rule, expressed as a JSON-formatted string. The structure is as follows:
	//
	// - **action**: String type, required. The action to perform when a match occurs. Valid values:
	//
	//     - **block**: Blocks the request.
	//
	//     - **challenge**: JavaScript Challenge.
	//
	//     - **watch**: Monitors the request.
	//
	// - **name**: String type, required. The name of the rule.
	//
	// - **condition**: Map type, required. The match conditions. The structure is as follows:
	//
	//     > If multiple match conditions are specified, they are evaluated using the AND logical operator.
	//
	//     - **field**: String type, required. The match field.
	//
	//     - **match_method**: String type, required. The match method.
	//
	//
	//
	//         > For more information about the valid values of **field*	- and **match_method**, see the supplementary description below the request parameter table.
	//
	//     - **header_name**: String type, optional. The name of the custom HTTP header field.
	//
	//         > This parameter is valid only when **field*	- is set to **header**.
	//
	//     - **content**: String type, required. The match content.
	//
	// - **ratelimit**: String type, required. The rate limiting field. You can collect frequency statistics based on IP addresses or custom headers. The structure is as follows:
	//
	//   - **interval**: Integer type, required. The statistical period. Unit: seconds.
	//
	//   - **ttl**: Integer type, required. The duration of the action. Unit: seconds.
	//
	//   - **threshold**: Integer type, required. The threshold.
	//
	//   - **subkey**: String type, optional. The name of the field. This parameter is required only when the statistical source is a header.
	//
	//   - **target**: String type, required. The statistical source. Valid values: **ip*	- and **header**.
	//
	// - **status_code**: String type, optional. Enabling status code field. You can collect statistics based on the number or frequency of status codes. The structure is as follows:
	//
	//   - **enabled**: Boolean type, required. Specifies whether to enable status code statistics.
	//
	//   - **code**: Integer type, required. Enabling status code. Valid values: **100*	- to **599**.
	//
	//   - **use_ratio**: Boolean type, required. Specifies whether to use a ratio.
	//
	//   - **ratio_threshold**: Integer type, optional. The ratio of enabling status code. When a ratio is used, the action is triggered only when the ratio of the corresponding status code reaches the **ratio_threshold**. Valid values: **1*	- to **100**.
	//
	//   - **count_threshold**: Integer type, optional. The number of times enabling status code appears. When a ratio is not used, the action is triggered only when the number of times the corresponding status code appears reaches the **count_threshold**. Valid values: **2*	- to **50000**.
	//
	// - **statistics**: String type, optional. The deduplication statistics. This parameter can be left empty. If it is left empty, deduplication is not performed. The structure is as follows:
	//
	//   - **mode**: String type, required. Specifies whether to enable deduplication for statistics. Valid values:
	//
	//     - **count**: no deduplication
	//
	//     - **distinct**: deduplication
	//
	//   - **field**: String type, required. The statistical source for deduplication. Valid values: **ip**, **header**, and **uri**.
	//
	//   - **header_name**: String type, optional. The name of the field. This parameter is required only when the statistical source is **header**.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"action":"block","name":"trdsss","statistics":{"mode":"count","field":"header","header_name":"hahah"},"ratelimit":{"interval":60,"ttl":300,"threshold":70,"target":"ip"},"status_code":{"enabled":true,"code":404,"use_ratio":true,"ratio_threshold":80,"count_threshold":2},"condition":[{"field":"ip","match_method":"belong","content":"1.1.1.1"}]}]
	RuleList *string `json:"RuleList,omitempty" xml:"RuleList,omitempty"`
}

func (s ConfigWebCCRuleV2Request) String() string {
	return dara.Prettify(s)
}

func (s ConfigWebCCRuleV2Request) GoString() string {
	return s.String()
}

func (s *ConfigWebCCRuleV2Request) GetDomain() *string {
	return s.Domain
}

func (s *ConfigWebCCRuleV2Request) GetExpires() *int64 {
	return s.Expires
}

func (s *ConfigWebCCRuleV2Request) GetRuleList() *string {
	return s.RuleList
}

func (s *ConfigWebCCRuleV2Request) SetDomain(v string) *ConfigWebCCRuleV2Request {
	s.Domain = &v
	return s
}

func (s *ConfigWebCCRuleV2Request) SetExpires(v int64) *ConfigWebCCRuleV2Request {
	s.Expires = &v
	return s
}

func (s *ConfigWebCCRuleV2Request) SetRuleList(v string) *ConfigWebCCRuleV2Request {
	s.RuleList = &v
	return s
}

func (s *ConfigWebCCRuleV2Request) Validate() error {
	return dara.Validate(s)
}
