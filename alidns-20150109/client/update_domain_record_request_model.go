// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDomainRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *UpdateDomainRecordRequest
	GetLang() *string
	SetLine(v string) *UpdateDomainRecordRequest
	GetLine() *string
	SetPriority(v int64) *UpdateDomainRecordRequest
	GetPriority() *int64
	SetRR(v string) *UpdateDomainRecordRequest
	GetRR() *string
	SetRecordId(v string) *UpdateDomainRecordRequest
	GetRecordId() *string
	SetTTL(v int64) *UpdateDomainRecordRequest
	GetTTL() *int64
	SetType(v string) *UpdateDomainRecordRequest
	GetType() *string
	SetUserClientIp(v string) *UpdateDomainRecordRequest
	GetUserClientIp() *string
	SetValue(v string) *UpdateDomainRecordRequest
	GetValue() *string
}

type UpdateDomainRecordRequest struct {
	// Specifies the language in which the system sends requests and receives responses. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The DNS line. Default value: **default**.
	//
	// For more information, see:
	//
	// <props="china">[DNS lines](https://help.aliyun.com/document_detail/29807.html).
	//
	// <props="intl">[DNS lines](https://www.alibabacloud.com/help/zh/doc-detail/29807.htm).
	//
	// example:
	//
	// default
	Line *string `json:"Line,omitempty" xml:"Line,omitempty"`
	// The priority of the MX record. Valid values: `[1,50]`.
	//
	// This parameter is required when the record type is MX.
	//
	// example:
	//
	// 1
	Priority *int64 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The host record.
	//
	// When you configure DNS resolution for a root domain name such as example.com, set this parameter to @.
	//
	// This parameter is required.
	//
	// example:
	//
	// @
	RR *string `json:"RR,omitempty" xml:"RR,omitempty"`
	// The ID of the DNS record. You can obtain the ID by calling the [DescribeDomainRecords](https://help.aliyun.com/document_detail/2357159.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 99*******
	RecordId *string `json:"RecordId,omitempty" xml:"RecordId,omitempty"`
	// The effective period of the parse. Default value: 600 seconds (10 minutes).
	//
	// For more information, see:
	//
	// <props="china">[TTL definition](https://help.aliyun.com/document_detail/29806.html).
	//
	// <props="intl">[TTL definition](https://www.alibabacloud.com/help/zh/doc-detail/29806.htm).
	//
	// example:
	//
	// 600
	TTL *int64 `json:"TTL,omitempty" xml:"TTL,omitempty"`
	// The type of the DNS record. For more information, see:
	//
	// <props="china">[DNS record types](https://help.aliyun.com/document_detail/29805.html).
	//
	// <props="intl">[DNS record types](https://www.alibabacloud.com/help/zh/doc-detail/29805.htm).
	//
	// This parameter is required.
	//
	// example:
	//
	// A
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The IP address of the client.
	//
	// example:
	//
	// 192.0.2.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
	// The value of the DNS record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 192.0.2.1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s UpdateDomainRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDomainRecordRequest) GoString() string {
	return s.String()
}

func (s *UpdateDomainRecordRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateDomainRecordRequest) GetLine() *string {
	return s.Line
}

func (s *UpdateDomainRecordRequest) GetPriority() *int64 {
	return s.Priority
}

func (s *UpdateDomainRecordRequest) GetRR() *string {
	return s.RR
}

func (s *UpdateDomainRecordRequest) GetRecordId() *string {
	return s.RecordId
}

func (s *UpdateDomainRecordRequest) GetTTL() *int64 {
	return s.TTL
}

func (s *UpdateDomainRecordRequest) GetType() *string {
	return s.Type
}

func (s *UpdateDomainRecordRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *UpdateDomainRecordRequest) GetValue() *string {
	return s.Value
}

func (s *UpdateDomainRecordRequest) SetLang(v string) *UpdateDomainRecordRequest {
	s.Lang = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetLine(v string) *UpdateDomainRecordRequest {
	s.Line = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetPriority(v int64) *UpdateDomainRecordRequest {
	s.Priority = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetRR(v string) *UpdateDomainRecordRequest {
	s.RR = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetRecordId(v string) *UpdateDomainRecordRequest {
	s.RecordId = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetTTL(v int64) *UpdateDomainRecordRequest {
	s.TTL = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetType(v string) *UpdateDomainRecordRequest {
	s.Type = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetUserClientIp(v string) *UpdateDomainRecordRequest {
	s.UserClientIp = &v
	return s
}

func (s *UpdateDomainRecordRequest) SetValue(v string) *UpdateDomainRecordRequest {
	s.Value = &v
	return s
}

func (s *UpdateDomainRecordRequest) Validate() error {
	return dara.Validate(s)
}
