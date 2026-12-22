// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainAdvanceConfigsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomainConfigs(v []*DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) *DescribeDomainAdvanceConfigsResponseBody
	GetDomainConfigs() []*DescribeDomainAdvanceConfigsResponseBodyDomainConfigs
	SetRequestId(v string) *DescribeDomainAdvanceConfigsResponseBody
	GetRequestId() *string
}

type DescribeDomainAdvanceConfigsResponseBody struct {
	// The detailed configuration information of the domain names.
	DomainConfigs []*DescribeDomainAdvanceConfigsResponseBodyDomainConfigs `json:"DomainConfigs,omitempty" xml:"DomainConfigs,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeDomainAdvanceConfigsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainAdvanceConfigsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainAdvanceConfigsResponseBody) GetDomainConfigs() []*DescribeDomainAdvanceConfigsResponseBodyDomainConfigs {
	return s.DomainConfigs
}

func (s *DescribeDomainAdvanceConfigsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainAdvanceConfigsResponseBody) SetDomainConfigs(v []*DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) *DescribeDomainAdvanceConfigsResponseBody {
	s.DomainConfigs = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBody) SetRequestId(v string) *DescribeDomainAdvanceConfigsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBody) Validate() error {
	if s.DomainConfigs != nil {
		for _, item := range s.DomainConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDomainAdvanceConfigsResponseBodyDomainConfigs struct {
	// The domain name.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The domain configuration.
	Profile *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile `json:"Profile,omitempty" xml:"Profile,omitempty" type:"Struct"`
}

func (s DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) GoString() string {
	return s.String()
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) GetProfile() *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	return s.Profile
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) SetDomain(v string) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs {
	s.Domain = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) SetProfile(v *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs {
	s.Profile = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigs) Validate() error {
	if s.Profile != nil {
		if err := s.Profile.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile struct {
	// The certificate status, which indicates the HTTPS protocol status. Valid values:
	//
	// - **0**: abnormal, such as no certificate uploaded or the uploaded certificate is invalid
	//
	// - **1**: normal, which indicates that a valid certificate is uploaded
	//
	// example:
	//
	// 1
	CertStatus *int32 `json:"CertStatus,omitempty" xml:"CertStatus,omitempty"`
	// The cluster type of the WAF instance. Valid values:
	//
	// - **0*	- (default): physical cluster
	//
	// - **1**: virtual cluster, which refers to a WAF exclusive cluster
	//
	// example:
	//
	// 0
	ClusterType *int32 `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// The CNAME address assigned by the WAF instance for the domain name configuration.
	//
	// example:
	//
	// ****dsbpkt75zeiok5mta2j5l7hggcrm.****.com
	Cname *string `json:"Cname,omitempty" xml:"Cname,omitempty"`
	// Specifies whether an exclusive IP address is used. Valid values:
	//
	// - **0**: no
	//
	// - **1**: yes
	//
	// example:
	//
	// 0
	ExclusiveVipStatus *int32 `json:"ExclusiveVipStatus,omitempty" xml:"ExclusiveVipStatus,omitempty"`
	// Specifies whether intelligent load balancing is enabled. Valid values:
	//
	// - **off**: no
	//
	// - **on**: yes
	//
	// example:
	//
	// on
	GSLBStatus *string `json:"GSLBStatus,omitempty" xml:"GSLBStatus,omitempty"`
	// The list of HTTP 2.0 ports.
	Http2Port []*int32 `json:"Http2Port,omitempty" xml:"Http2Port,omitempty" type:"Repeated"`
	// The list of HTTP ports.
	HttpPort []*int32 `json:"HttpPort,omitempty" xml:"HttpPort,omitempty" type:"Repeated"`
	// The list of HTTPS ports.
	HttpsPort []*int32 `json:"HttpsPort,omitempty" xml:"HttpsPort,omitempty" type:"Repeated"`
	// Specifies whether IPv6 security protection is started. Valid values:
	//
	// - **0**: shutdown
	//
	// - **1**: started
	//
	// example:
	//
	// 1
	Ipv6Status *int32 `json:"Ipv6Status,omitempty" xml:"Ipv6Status,omitempty"`
	// The type of the CNAME parse record. Valid values:
	//
	// - **-1**: points to the origin server
	//
	// - **0**: points to the IP address of the WAF instance
	//
	// - **1**: points to the virtual cluster IP address of WAF
	//
	// example:
	//
	// 0
	ResolvedType *int32 `json:"ResolvedType,omitempty" xml:"ResolvedType,omitempty"`
	// The list of origin server addresses.
	//
	// example:
	//
	// ["39.XX.XX.197"]
	Rs []*string `json:"Rs,omitempty" xml:"Rs,omitempty" type:"Repeated"`
	// The service status of the IP address of the WAF instance or the virtual cluster IP address of WAF that is currently in use. Valid values:
	//
	// - **0**: normal
	//
	// - **1**: scrubs traffic
	//
	// - **2**: blackhole filtering status
	//
	// example:
	//
	// 0
	VipServiceStatus *int32 `json:"VipServiceStatus,omitempty" xml:"VipServiceStatus,omitempty"`
}

func (s DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GoString() string {
	return s.String()
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetCertStatus() *int32 {
	return s.CertStatus
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetClusterType() *int32 {
	return s.ClusterType
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetCname() *string {
	return s.Cname
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetExclusiveVipStatus() *int32 {
	return s.ExclusiveVipStatus
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetGSLBStatus() *string {
	return s.GSLBStatus
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetHttp2Port() []*int32 {
	return s.Http2Port
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetHttpPort() []*int32 {
	return s.HttpPort
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetHttpsPort() []*int32 {
	return s.HttpsPort
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetIpv6Status() *int32 {
	return s.Ipv6Status
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetResolvedType() *int32 {
	return s.ResolvedType
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetRs() []*string {
	return s.Rs
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) GetVipServiceStatus() *int32 {
	return s.VipServiceStatus
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetCertStatus(v int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.CertStatus = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetClusterType(v int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.ClusterType = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetCname(v string) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.Cname = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetExclusiveVipStatus(v int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.ExclusiveVipStatus = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetGSLBStatus(v string) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.GSLBStatus = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetHttp2Port(v []*int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.Http2Port = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetHttpPort(v []*int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.HttpPort = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetHttpsPort(v []*int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.HttpsPort = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetIpv6Status(v int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.Ipv6Status = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetResolvedType(v int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.ResolvedType = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetRs(v []*string) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.Rs = v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) SetVipServiceStatus(v int32) *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile {
	s.VipServiceStatus = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsResponseBodyDomainConfigsProfile) Validate() error {
	return dara.Validate(s)
}
