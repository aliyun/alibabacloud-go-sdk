// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeDomainResourceResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeDomainResourceResponseBody
	GetTotalCount() *int64
	SetWebRules(v []*DescribeDomainResourceResponseBodyWebRules) *DescribeDomainResourceResponseBody
	GetWebRules() []*DescribeDomainResourceResponseBodyWebRules
}

type DescribeDomainResourceResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 39499F01-19D9-4EA4-A0E9-C6014BA5CDBE
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of forwarding rules for website services returned.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The configurations of the forwarding rules for website services.
	WebRules []*DescribeDomainResourceResponseBodyWebRules `json:"WebRules,omitempty" xml:"WebRules,omitempty" type:"Repeated"`
}

func (s DescribeDomainResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResourceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainResourceResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeDomainResourceResponseBody) GetWebRules() []*DescribeDomainResourceResponseBodyWebRules {
	return s.WebRules
}

func (s *DescribeDomainResourceResponseBody) SetRequestId(v string) *DescribeDomainResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainResourceResponseBody) SetTotalCount(v int64) *DescribeDomainResourceResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeDomainResourceResponseBody) SetWebRules(v []*DescribeDomainResourceResponseBodyWebRules) *DescribeDomainResourceResponseBody {
	s.WebRules = v
	return s
}

func (s *DescribeDomainResourceResponseBody) Validate() error {
	if s.WebRules != nil {
		for _, item := range s.WebRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDomainResourceResponseBodyWebRules struct {
	// The IP addresses in the blacklist for the domain name.
	BlackList []*string `json:"BlackList,omitempty" xml:"BlackList,omitempty" type:"Repeated"`
	// Indicates whether Frequency Control protection is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// true
	CcEnabled *bool `json:"CcEnabled,omitempty" xml:"CcEnabled,omitempty"`
	// Indicates whether custom Frequency Control protection is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// true
	CcRuleEnabled *bool `json:"CcRuleEnabled,omitempty" xml:"CcRuleEnabled,omitempty"`
	// The mode of Frequency Control protection. Valid values:
	//
	// - **default**: Normal mode.
	//
	// - **gf_under_attack**: Emergency mode.
	//
	// - **gf_sos_verify**: Strict mode.
	//
	// - **gf_sos_enhance**: Super Strict mode.
	//
	// example:
	//
	// default
	CcTemplate *string `json:"CcTemplate,omitempty" xml:"CcTemplate,omitempty"`
	// The name of the SSL certificate used by the domain name.
	//
	// example:
	//
	// 49944XX.pem
	CertName *string `json:"CertName,omitempty" xml:"CertName,omitempty"`
	// The CNAME record assigned by Anti-DDoS Pro or Anti-DDoS Premium to the domain name.
	//
	// example:
	//
	// 0ekb69x3j9wvXXXX.aliyunddosXXXX.com
	Cname *string `json:"Cname,omitempty" xml:"Cname,omitempty"`
	// The custom cipher suites.
	CustomCiphers []*string `json:"CustomCiphers,omitempty" xml:"CustomCiphers,omitempty" type:"Repeated"`
	// The domain name of the website service.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Indicates whether HTTP/2 is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// false
	Http2Enable *bool `json:"Http2Enable,omitempty" xml:"Http2Enable,omitempty"`
	// Indicates whether HTTPS force redirect is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// false
	Http2HttpsEnable *bool `json:"Http2HttpsEnable,omitempty" xml:"Http2HttpsEnable,omitempty"`
	// Indicates whether HTTP back-to-origin is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// false
	Https2HttpEnable *bool `json:"Https2HttpEnable,omitempty" xml:"Https2HttpEnable,omitempty"`
	// The advanced HTTPS settings. These settings take effect only when the website protocol type supports HTTPS (the value of **ProxyType*	- includes **https**). The value is a JSON string that contains the following fields:
	//
	// - **Http2https**: Integer type | Indicates whether HTTPS force redirect is enabled. Valid values: **0*	- (disabled) and **1*	- (enabled).
	//
	// - **Https2http**: Integer type | Indicates whether HTTP back-to-origin is enabled. Valid values: **0*	- (disabled) and **1*	- (enabled).
	//
	// - **Http2**: Integer type | Indicates whether HTTP/2 is enabled. Valid values: **0*	- (disabled) and **1*	- (enabled).
	//
	// example:
	//
	// {"Https2http":0,"Http2":0,"Http2https":0}
	HttpsExt *string `json:"HttpsExt,omitempty" xml:"HttpsExt,omitempty"`
	// The IDs of the Anti-DDoS Pro or Anti-DDoS Premium instances associated with the domain name.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// Indicates whether Online Certificate Status Protocol (OCSP) is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// false
	OcspEnabled *bool `json:"OcspEnabled,omitempty" xml:"OcspEnabled,omitempty"`
	// The type of the back-to-origin load balancing algorithm. Valid values:
	//
	// - **ip_hash**: IP hash algorithm. This algorithm maps requests based on the source IP addresses and directs all requests from the same IP address to the same origin server.
	//
	// - **rr**: Round-robin algorithm. This algorithm is used to allocate requests to different origin servers in turn.
	//
	// - **least_time**: Least-time algorithm. This algorithm uses intelligent DNS resolution capability to ensure the shortest latency for service traffic across the entire link from the protection node to the origin server when you forward the traffic back.
	//
	// example:
	//
	// ip_hash
	PolicyMode *string `json:"PolicyMode,omitempty" xml:"PolicyMode,omitempty"`
	// Indicates whether Anti-DDoS Pro or Anti-DDoS Premium forwards traffic for the website service. Valid values:
	//
	// - **true**: Traffic is forwarded.
	//
	// - **false**: Traffic forwarding is stopped.
	//
	// example:
	//
	// true
	ProxyEnabled *bool `json:"ProxyEnabled,omitempty" xml:"ProxyEnabled,omitempty"`
	// The protocol and port configurations of the website.
	ProxyTypes []*DescribeDomainResourceResponseBodyWebRulesProxyTypes `json:"ProxyTypes,omitempty" xml:"ProxyTypes,omitempty" type:"Repeated"`
	// The reason why the domain name is penalized for violations. Valid values:
	//
	// - **1**: The domain name does not have an ICP filing.
	//
	// - **2**: The business operated by the domain name does not meet regulatory requirements.
	//
	// If both reasons **1*	- and **2*	- apply, this parameter returns **2**.
	//
	// example:
	//
	// 1
	PunishReason *int32 `json:"PunishReason,omitempty" xml:"PunishReason,omitempty"`
	// Indicates whether the domain name is penalized for violations. Valid values:
	//
	// - **true**: The domain name is penalized. You can check the **PunishReason*	- parameter for the specific reason.
	//
	// - **false**: The domain name is not penalized.
	//
	// example:
	//
	// false
	PunishStatus *bool `json:"PunishStatus,omitempty" xml:"PunishStatus,omitempty"`
	// The addresses of the origin servers.
	RealServers []*string `json:"RealServers,omitempty" xml:"RealServers,omitempty" type:"Repeated"`
	// The address type of the origin server. Valid values:
	//
	// - **0**: IP address.
	//
	// - **1**: domain name.
	//
	// example:
	//
	// 0
	RsType *int32 `json:"RsType,omitempty" xml:"RsType,omitempty"`
	// Indicates whether TLS 1.3 is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// false
	Ssl13Enabled *bool `json:"Ssl13Enabled,omitempty" xml:"Ssl13Enabled,omitempty"`
	// The type of the cipher suite. Valid values:
	//
	// - **default**: custom cipher suite.
	//
	// - **all**: all cipher suites.
	//
	// - **strong**: strong cipher suite.
	//
	// - **improved**: enhanced cipher suite.
	//
	// example:
	//
	// default
	SslCiphers *string `json:"SslCiphers,omitempty" xml:"SslCiphers,omitempty"`
	// The TLS version. Valid values:
	//
	// - **tls1.0**: TLS 1.0 and later.
	//
	// - **tls1.1**: TLS 1.1 and later.
	//
	// - **tls1.2**: TLS 1.2 and later.
	//
	// example:
	//
	// tls1.0
	SslProtocols *string `json:"SslProtocols,omitempty" xml:"SslProtocols,omitempty"`
	// The IP addresses in the whitelist for the domain name.
	WhiteList []*string `json:"WhiteList,omitempty" xml:"WhiteList,omitempty" type:"Repeated"`
}

func (s DescribeDomainResourceResponseBodyWebRules) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResourceResponseBodyWebRules) GoString() string {
	return s.String()
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetBlackList() []*string {
	return s.BlackList
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetCcEnabled() *bool {
	return s.CcEnabled
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetCcRuleEnabled() *bool {
	return s.CcRuleEnabled
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetCcTemplate() *string {
	return s.CcTemplate
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetCertName() *string {
	return s.CertName
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetCname() *string {
	return s.Cname
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetCustomCiphers() []*string {
	return s.CustomCiphers
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetHttp2Enable() *bool {
	return s.Http2Enable
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetHttp2HttpsEnable() *bool {
	return s.Http2HttpsEnable
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetHttps2HttpEnable() *bool {
	return s.Https2HttpEnable
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetHttpsExt() *string {
	return s.HttpsExt
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetOcspEnabled() *bool {
	return s.OcspEnabled
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetPolicyMode() *string {
	return s.PolicyMode
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetProxyEnabled() *bool {
	return s.ProxyEnabled
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetProxyTypes() []*DescribeDomainResourceResponseBodyWebRulesProxyTypes {
	return s.ProxyTypes
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetPunishReason() *int32 {
	return s.PunishReason
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetPunishStatus() *bool {
	return s.PunishStatus
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetRealServers() []*string {
	return s.RealServers
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetRsType() *int32 {
	return s.RsType
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetSsl13Enabled() *bool {
	return s.Ssl13Enabled
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetSslCiphers() *string {
	return s.SslCiphers
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetSslProtocols() *string {
	return s.SslProtocols
}

func (s *DescribeDomainResourceResponseBodyWebRules) GetWhiteList() []*string {
	return s.WhiteList
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetBlackList(v []*string) *DescribeDomainResourceResponseBodyWebRules {
	s.BlackList = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetCcEnabled(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.CcEnabled = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetCcRuleEnabled(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.CcRuleEnabled = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetCcTemplate(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.CcTemplate = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetCertName(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.CertName = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetCname(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.Cname = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetCustomCiphers(v []*string) *DescribeDomainResourceResponseBodyWebRules {
	s.CustomCiphers = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetDomain(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.Domain = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetHttp2Enable(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.Http2Enable = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetHttp2HttpsEnable(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.Http2HttpsEnable = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetHttps2HttpEnable(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.Https2HttpEnable = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetHttpsExt(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.HttpsExt = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetInstanceIds(v []*string) *DescribeDomainResourceResponseBodyWebRules {
	s.InstanceIds = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetOcspEnabled(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.OcspEnabled = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetPolicyMode(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.PolicyMode = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetProxyEnabled(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.ProxyEnabled = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetProxyTypes(v []*DescribeDomainResourceResponseBodyWebRulesProxyTypes) *DescribeDomainResourceResponseBodyWebRules {
	s.ProxyTypes = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetPunishReason(v int32) *DescribeDomainResourceResponseBodyWebRules {
	s.PunishReason = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetPunishStatus(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.PunishStatus = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetRealServers(v []*string) *DescribeDomainResourceResponseBodyWebRules {
	s.RealServers = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetRsType(v int32) *DescribeDomainResourceResponseBodyWebRules {
	s.RsType = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetSsl13Enabled(v bool) *DescribeDomainResourceResponseBodyWebRules {
	s.Ssl13Enabled = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetSslCiphers(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.SslCiphers = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetSslProtocols(v string) *DescribeDomainResourceResponseBodyWebRules {
	s.SslProtocols = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) SetWhiteList(v []*string) *DescribeDomainResourceResponseBodyWebRules {
	s.WhiteList = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRules) Validate() error {
	if s.ProxyTypes != nil {
		for _, item := range s.ProxyTypes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDomainResourceResponseBodyWebRulesProxyTypes struct {
	// The ports used by the website to provide external services.
	ProxyPorts []*string `json:"ProxyPorts,omitempty" xml:"ProxyPorts,omitempty" type:"Repeated"`
	// The protocol type used by the website to provide external services. Valid values:
	//
	// - **http**: HTTP.
	//
	// - **https**: HTTPS.
	//
	// - **websocket**: WebSocket.
	//
	// - **websockets**: WebSockets.
	//
	// example:
	//
	// http
	ProxyType *string `json:"ProxyType,omitempty" xml:"ProxyType,omitempty"`
}

func (s DescribeDomainResourceResponseBodyWebRulesProxyTypes) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResourceResponseBodyWebRulesProxyTypes) GoString() string {
	return s.String()
}

func (s *DescribeDomainResourceResponseBodyWebRulesProxyTypes) GetProxyPorts() []*string {
	return s.ProxyPorts
}

func (s *DescribeDomainResourceResponseBodyWebRulesProxyTypes) GetProxyType() *string {
	return s.ProxyType
}

func (s *DescribeDomainResourceResponseBodyWebRulesProxyTypes) SetProxyPorts(v []*string) *DescribeDomainResourceResponseBodyWebRulesProxyTypes {
	s.ProxyPorts = v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRulesProxyTypes) SetProxyType(v string) *DescribeDomainResourceResponseBodyWebRulesProxyTypes {
	s.ProxyType = &v
	return s
}

func (s *DescribeDomainResourceResponseBodyWebRulesProxyTypes) Validate() error {
	return dara.Validate(s)
}
