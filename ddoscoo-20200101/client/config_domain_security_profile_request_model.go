// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigDomainSecurityProfileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCluster(v string) *ConfigDomainSecurityProfileRequest
	GetCluster() *string
	SetConfig(v string) *ConfigDomainSecurityProfileRequest
	GetConfig() *string
	SetDomain(v string) *ConfigDomainSecurityProfileRequest
	GetDomain() *string
}

type ConfigDomainSecurityProfileRequest struct {
	// This parameter is not used.
	//
	// example:
	//
	// default
	Cluster *string `json:"Cluster,omitempty" xml:"Cluster,omitempty"`
	// The configuration of the Anti-DDoS Global Mitigation Policy for website services. The structure is as follows:
	//
	// - **global_rule_mode**: the protection level of the global mitigation policy. Data type: String. This parameter is optional. Valid values:
	//
	//     - **weak**: Loose
	//
	//     - **default**: Normal
	//
	//     - **hard**: Strict
	//
	// - **global_rule_enable**: the enabling status of the global mitigation policy. Data type: Integer. This parameter is optional. Valid values:
	//
	//     - **0**: disabled
	//
	//     - **1**: enabled
	//
	// The configuration of the custom mitigation policies and blacklist/whitelist protection policies for website services. The structure is as follows:
	//
	// - **bwlist_enable**: the enabling status of the blacklist/whitelist for custom mitigation policies. Data type: Integer. This parameter is optional. Valid values:
	//
	//     - **0**: disabled
	//
	//     - **1**: enabled
	//
	// This parameter is required.
	//
	// example:
	//
	// {"global_rule_mode":"hard"}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The domain name of the website service.
	//
	// > The domain name must be configured with a traffic forwarding rule for website services. You can call [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) to query all domain names.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
}

func (s ConfigDomainSecurityProfileRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigDomainSecurityProfileRequest) GoString() string {
	return s.String()
}

func (s *ConfigDomainSecurityProfileRequest) GetCluster() *string {
	return s.Cluster
}

func (s *ConfigDomainSecurityProfileRequest) GetConfig() *string {
	return s.Config
}

func (s *ConfigDomainSecurityProfileRequest) GetDomain() *string {
	return s.Domain
}

func (s *ConfigDomainSecurityProfileRequest) SetCluster(v string) *ConfigDomainSecurityProfileRequest {
	s.Cluster = &v
	return s
}

func (s *ConfigDomainSecurityProfileRequest) SetConfig(v string) *ConfigDomainSecurityProfileRequest {
	s.Config = &v
	return s
}

func (s *ConfigDomainSecurityProfileRequest) SetDomain(v string) *ConfigDomainSecurityProfileRequest {
	s.Domain = &v
	return s
}

func (s *ConfigDomainSecurityProfileRequest) Validate() error {
	return dara.Validate(s)
}
