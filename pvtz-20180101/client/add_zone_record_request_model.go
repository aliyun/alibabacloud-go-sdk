// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddZoneRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddZoneRecordRequest
	GetClientToken() *string
	SetLang(v string) *AddZoneRecordRequest
	GetLang() *string
	SetLine(v string) *AddZoneRecordRequest
	GetLine() *string
	SetPriority(v int32) *AddZoneRecordRequest
	GetPriority() *int32
	SetRemark(v string) *AddZoneRecordRequest
	GetRemark() *string
	SetRr(v string) *AddZoneRecordRequest
	GetRr() *string
	SetTtl(v int32) *AddZoneRecordRequest
	GetTtl() *int32
	SetType(v string) *AddZoneRecordRequest
	GetType() *string
	SetUserClientIp(v string) *AddZoneRecordRequest
	GetUserClientIp() *string
	SetValue(v string) *AddZoneRecordRequest
	GetValue() *string
	SetWeight(v int32) *AddZoneRecordRequest
	GetWeight() *int32
	SetZoneId(v string) *AddZoneRecordRequest
	GetZoneId() *string
}

type AddZoneRecordRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The token can contain a maximum of 64 ASCII characters.
	//
	// example:
	//
	// 6447728c8578e66aacf062d2df4446dc
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The language of the response. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// Default value: en.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The source of the DNS query. Valid values:
	//
	// - default: The default DNS line, which is equivalent to a global line. We recommend that you configure the default line as a fallback to ensure that a DNS record is returned when no intelligent line is matched.
	//
	// - Alibaba Cloud line: Indicates that the DNS query originates from Alibaba Cloud, including the public cloud, Finance Cloud, and Gov Cloud.
	//
	// - Custom line: Allows you to customize internal domain name resolution to return specific IP addresses for DNS queries from a specific CIDR block.
	//
	// > - Only domain names in built-in authoritative accelerated zones support adding DNS query source lines.
	//
	// > - To select the default resolution, enter default. For the Alibaba Cloud line and custom lines, you must enter the specified line code.
	//
	// Example: aliyun_r_cn-beijing-a.
	//
	// example:
	//
	// default
	Line *string `json:"Line,omitempty" xml:"Line,omitempty"`
	// The priority of the MX record. A smaller value indicates a higher priority. Valid values: **[1,99]**.
	//
	// example:
	//
	// 5
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The remark.
	//
	// example:
	//
	// en
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The hostname record. The hostname record is the prefix of the domain name. Common values include www, @, 	- (wildcard DNS record), and mail (commonly used for email).
	//
	// For example, to resolve @.example.com, set the hostname record to @ instead of leaving it empty.
	//
	// This parameter is required.
	//
	// example:
	//
	// www
	Rr *string `json:"Rr,omitempty" xml:"Rr,omitempty"`
	// The local cache time-to-live (TTL). Valid values: 5, 30, 60, 3600 (1 hour), 43200 (12 hours), and 86400 (24 hours). Unit: seconds. Default value: 60.
	//
	// example:
	//
	// 60
	Ttl *int32 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
	// The type of the DNS record. Valid values:
	//
	// - **A**: Maps the domain name to an IPv4 address in dotted-decimal format.
	//
	// - **AAAA**: Maps the domain name to an IPv6 address.
	//
	// - **CNAME**: Maps the domain name to another domain name.
	//
	// - **TXT**: Specifies a text string up to 255 characters in length. It is typically used for Sender Policy Framework (SPF) records to prevent spam.
	//
	// - **MX**: Maps the domain name to the domain name of a mail server.
	//
	// - **PTR**: Maps an IP address to a domain name.
	//
	// - **SRV**: Records the server that provides a specific service. The format is priority weight port target address, with each item separated by a space.
	//
	// > Before adding a PTR record, you must configure a reverse resolution zone. For more information, see [Reverse resolution and PTR records](https://help.aliyun.com/document_detail/2592976.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// A
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The IP address of the user.
	//
	// example:
	//
	// 127.0.XX.XX
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
	// The record value. Specify the record value based on the DNS record type.
	//
	// This parameter is required.
	//
	// example:
	//
	// 114.55.XX.XX
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The weight value. The value must be an integer from 1 to 100. Default value: 1. You can set different weight values for each address so that DNS queries return addresses based on the weight ratio.
	//
	// example:
	//
	// 1
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
	// The zone ID, which is the unique identifier of the zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// df2d03865266bd9842306db586d3****
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s AddZoneRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s AddZoneRecordRequest) GoString() string {
	return s.String()
}

func (s *AddZoneRecordRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddZoneRecordRequest) GetLang() *string {
	return s.Lang
}

func (s *AddZoneRecordRequest) GetLine() *string {
	return s.Line
}

func (s *AddZoneRecordRequest) GetPriority() *int32 {
	return s.Priority
}

func (s *AddZoneRecordRequest) GetRemark() *string {
	return s.Remark
}

func (s *AddZoneRecordRequest) GetRr() *string {
	return s.Rr
}

func (s *AddZoneRecordRequest) GetTtl() *int32 {
	return s.Ttl
}

func (s *AddZoneRecordRequest) GetType() *string {
	return s.Type
}

func (s *AddZoneRecordRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *AddZoneRecordRequest) GetValue() *string {
	return s.Value
}

func (s *AddZoneRecordRequest) GetWeight() *int32 {
	return s.Weight
}

func (s *AddZoneRecordRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *AddZoneRecordRequest) SetClientToken(v string) *AddZoneRecordRequest {
	s.ClientToken = &v
	return s
}

func (s *AddZoneRecordRequest) SetLang(v string) *AddZoneRecordRequest {
	s.Lang = &v
	return s
}

func (s *AddZoneRecordRequest) SetLine(v string) *AddZoneRecordRequest {
	s.Line = &v
	return s
}

func (s *AddZoneRecordRequest) SetPriority(v int32) *AddZoneRecordRequest {
	s.Priority = &v
	return s
}

func (s *AddZoneRecordRequest) SetRemark(v string) *AddZoneRecordRequest {
	s.Remark = &v
	return s
}

func (s *AddZoneRecordRequest) SetRr(v string) *AddZoneRecordRequest {
	s.Rr = &v
	return s
}

func (s *AddZoneRecordRequest) SetTtl(v int32) *AddZoneRecordRequest {
	s.Ttl = &v
	return s
}

func (s *AddZoneRecordRequest) SetType(v string) *AddZoneRecordRequest {
	s.Type = &v
	return s
}

func (s *AddZoneRecordRequest) SetUserClientIp(v string) *AddZoneRecordRequest {
	s.UserClientIp = &v
	return s
}

func (s *AddZoneRecordRequest) SetValue(v string) *AddZoneRecordRequest {
	s.Value = &v
	return s
}

func (s *AddZoneRecordRequest) SetWeight(v int32) *AddZoneRecordRequest {
	s.Weight = &v
	return s
}

func (s *AddZoneRecordRequest) SetZoneId(v string) *AddZoneRecordRequest {
	s.ZoneId = &v
	return s
}

func (s *AddZoneRecordRequest) Validate() error {
	return dara.Validate(s)
}
