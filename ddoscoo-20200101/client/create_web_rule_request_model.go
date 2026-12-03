// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWebRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenseId(v string) *CreateWebRuleRequest
	GetDefenseId() *string
	SetDomain(v string) *CreateWebRuleRequest
	GetDomain() *string
	SetHttpsExt(v string) *CreateWebRuleRequest
	GetHttpsExt() *string
	SetInstanceIds(v []*string) *CreateWebRuleRequest
	GetInstanceIds() []*string
	SetResourceGroupId(v string) *CreateWebRuleRequest
	GetResourceGroupId() *string
	SetRsType(v int32) *CreateWebRuleRequest
	GetRsType() *int32
	SetRules(v string) *CreateWebRuleRequest
	GetRules() *string
}

type CreateWebRuleRequest struct {
	// The protection ID to be associated. This parameter applies to scenarios where other cloud services, such as Object Storage Service (OSS), are integrated with Anti-DDoS Pro and Anti-DDoS Premium.
	//
	// > This parameter is in internal testing. Do not use it for now.
	//
	// Example: If your OSS service is integrated with Anti-DDoS Pro and Anti-DDoS Premium, Anti-DDoS Pro and Anti-DDoS Premium allocates an IP resource pool to the OSS production account. Each IP resource corresponds to a unique protection ID. A protection ID is a CNAME address that is parsed to the corresponding IP Address of Anti-DDoS Proxy instance by default. Protection IDs, which are CNAME addresses, can be parsed to reuse the same IP address for flexible scheduling.
	//
	// > You cannot specify both **InstanceIds*	- and **DefenseId*	- at the same time.
	//
	// example:
	//
	// testid
	DefenseId *string `json:"DefenseId,omitempty" xml:"DefenseId,omitempty"`
	// The domain name of the website that you want to add to Anti-DDoS Pro and Anti-DDoS Premium for protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The advanced HTTPS settings. These settings take effect only when the website protocol type supports HTTPS, which means **ProxyType*	- includes **https**. The value is a string that represents a JSON struct. The JSON struct contains the following fields:
	//
	// - **Http2https**: Integer | Optional | Specifies whether to enable the forcible redirect feature for HTTPS. Valid values: **0*	- (disabled) and **1*	- (enabled). Default value: **0**.
	//
	//     This setting applies when your website supports both HTTP and HTTPS. After you enable this setting, all HTTP requests are forcibly redirected to HTTPS requests, and the default redirect port is 443.
	//
	// - **Https2http**: Integer | Optional | Specifies whether to enable the HTTP back-to-origin feature. Valid values: **0*	- (disabled) and **1*	- (enabled). Default value: **0**.
	//
	//     This setting applies when your website does not support HTTPS back-to-origin. After you enable this setting, all HTTPS requests are forwarded to the origin server over HTTP (WebSocket requests are forwarded over WebSocket), and the default back-to-origin port is 80.
	//
	// - **Http2**: Integer | Optional | Specifies whether to enable HTTP/2. Valid values: **0*	- (disabled) and **1*	- (enabled). Default value: **0**.
	//
	//     After you enable this setting, the protocol version is HTTP/2.
	//
	// example:
	//
	// {"Http2":1,"Http2https":1,"Https2http":1}
	HttpsExt *string `json:"HttpsExt,omitempty" xml:"HttpsExt,omitempty"`
	// The IDs of the Anti-DDoS Pro or Anti-DDoS Premium instances to be associated.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The ID of the resource group to which the Anti-DDoS Pro or Anti-DDoS Premium instance belongs in Resource Management. Default value: null, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The address type of the origin server. Valid values:
	//
	// - **0**: the IP address of the origin server.
	//
	// - **1**: the domain name of the origin server. This value is typically used when other proxy services, such as WAF, are deployed between the origin server and Anti-DDoS Pro or Anti-DDoS Premium. It specifically refers to the redirect address of the proxy service, such as the CNAME address of WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	RsType *int32 `json:"RsType,omitempty" xml:"RsType,omitempty"`
	// The detailed configuration of the forwarding rule for website services. The value is a string that represents a JSON array. Each element in the JSON array is a JSON struct that contains the following fields:
	//
	// - **ProxyRules**: JSON array | Required | The information about the origin server, including the port number and server address. Each element in the array is a JSON struct that contains the following fields:
	//
	//     - **ProxyPort**: Integer | Required | The port number corresponding to the protocol.
	//
	//     - **RealServers**: String array | Required | The server addresses.
	//
	// - **ProxyType**: String | Required | The protocol type of the website. Valid values: **http**, **https**, **websocket**, and **websockets**.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"ProxyRules":[{"ProxyPort":443,"RealServers":["192.1.XX.XX"]}],"ProxyType":"https"}]
	Rules *string `json:"Rules,omitempty" xml:"Rules,omitempty"`
}

func (s CreateWebRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWebRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateWebRuleRequest) GetDefenseId() *string {
	return s.DefenseId
}

func (s *CreateWebRuleRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateWebRuleRequest) GetHttpsExt() *string {
	return s.HttpsExt
}

func (s *CreateWebRuleRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *CreateWebRuleRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateWebRuleRequest) GetRsType() *int32 {
	return s.RsType
}

func (s *CreateWebRuleRequest) GetRules() *string {
	return s.Rules
}

func (s *CreateWebRuleRequest) SetDefenseId(v string) *CreateWebRuleRequest {
	s.DefenseId = &v
	return s
}

func (s *CreateWebRuleRequest) SetDomain(v string) *CreateWebRuleRequest {
	s.Domain = &v
	return s
}

func (s *CreateWebRuleRequest) SetHttpsExt(v string) *CreateWebRuleRequest {
	s.HttpsExt = &v
	return s
}

func (s *CreateWebRuleRequest) SetInstanceIds(v []*string) *CreateWebRuleRequest {
	s.InstanceIds = v
	return s
}

func (s *CreateWebRuleRequest) SetResourceGroupId(v string) *CreateWebRuleRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateWebRuleRequest) SetRsType(v int32) *CreateWebRuleRequest {
	s.RsType = &v
	return s
}

func (s *CreateWebRuleRequest) SetRules(v string) *CreateWebRuleRequest {
	s.Rules = &v
	return s
}

func (s *CreateWebRuleRequest) Validate() error {
	return dara.Validate(s)
}
