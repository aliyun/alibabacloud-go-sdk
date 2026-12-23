// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateBatchDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainRecordInfo(v []*OperateBatchDomainRequestDomainRecordInfo) *OperateBatchDomainRequest
	GetDomainRecordInfo() []*OperateBatchDomainRequestDomainRecordInfo
	SetLang(v string) *OperateBatchDomainRequest
	GetLang() *string
	SetType(v string) *OperateBatchDomainRequest
	GetType() *string
}

type OperateBatchDomainRequest struct {
	// The data submitted by the user. A maximum of 200 data entries are supported.
	//
	// This parameter is required.
	DomainRecordInfo []*OperateBatchDomainRequestDomainRecordInfo `json:"DomainRecordInfo,omitempty" xml:"DomainRecordInfo,omitempty" type:"Repeated"`
	// The language of the response. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// Default value: zh.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The type of the batch operation. Valid values:
	//
	// - **DOMAIN_ADD**: adds domain names in batches.
	//
	// - **DOMAIN_DEL**: deletes domain names in batches.
	//
	// - **RR_ADD**: adds DNS records in batches.
	//
	// - **RR_DEL**: deletes DNS records in batches. This operation deletes DNS records that meet the N.RR, N.VALUE, or N.RR&N.VALUE conditions. If neither N.RR nor N.VALUE is specified, all DNS records under the domain name specified by DomainRecordInfo.N.Domain are deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// RR_ADD
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s OperateBatchDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateBatchDomainRequest) GoString() string {
	return s.String()
}

func (s *OperateBatchDomainRequest) GetDomainRecordInfo() []*OperateBatchDomainRequestDomainRecordInfo {
	return s.DomainRecordInfo
}

func (s *OperateBatchDomainRequest) GetLang() *string {
	return s.Lang
}

func (s *OperateBatchDomainRequest) GetType() *string {
	return s.Type
}

func (s *OperateBatchDomainRequest) SetDomainRecordInfo(v []*OperateBatchDomainRequestDomainRecordInfo) *OperateBatchDomainRequest {
	s.DomainRecordInfo = v
	return s
}

func (s *OperateBatchDomainRequest) SetLang(v string) *OperateBatchDomainRequest {
	s.Lang = &v
	return s
}

func (s *OperateBatchDomainRequest) SetType(v string) *OperateBatchDomainRequest {
	s.Type = &v
	return s
}

func (s *OperateBatchDomainRequest) Validate() error {
	if s.DomainRecordInfo != nil {
		for _, item := range s.DomainRecordInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type OperateBatchDomainRequestDomainRecordInfo struct {
	// The domain name.
	//
	// > For the data submitted by the user, N starts from 1, and a maximum of 200 data entries are supported. Do not exceed 200 data entries due to HTTP request header limits.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The source of the DNS resolution request. Default value: default.
	//
	// example:
	//
	// default
	Line *string `json:"Line,omitempty" xml:"Line,omitempty"`
	// The new host record. This parameter is used only for modification operations and is not supported for external users.
	//
	// example:
	//
	// mail
	NewRr *string `json:"NewRr,omitempty" xml:"NewRr,omitempty"`
	// The new record type code. This parameter is used only for modification operations and is not supported for external users.
	//
	// example:
	//
	// AAAA
	NewType *string `json:"NewType,omitempty" xml:"NewType,omitempty"`
	// The new record value. This parameter is used only for modification operations and is not supported for external users.
	//
	// example:
	//
	// 114.92.XX.XX
	NewValue *string `json:"NewValue,omitempty" xml:"NewValue,omitempty"`
	// The priority of the MX record.
	//
	// Required when the record type is MX. Default value: 10.
	//
	// example:
	//
	// 5
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The host record.
	//
	// > Required when the batch operation type is **RR_ADD*	- or **RR_DEL**.
	//
	// example:
	//
	// zhaohui
	Rr *string `json:"Rr,omitempty" xml:"Rr,omitempty"`
	// The effective period. Unit: seconds. Default value: ***600***.
	//
	// example:
	//
	// 600
	Ttl *int32 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
	// The type of the DNS record. Examples: A, AAAA, TXT, MX, and CNAME.
	//
	// > Required when the batch operation type is **RR_ADD*	- or **RR_DEL**.
	//
	// example:
	//
	// MX
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The value of the DNS record.
	//
	// > Required when the batch operation type is **RR_ADD*	- or **RR_DEL**.
	//
	// example:
	//
	// fd87da3c4528844d45af39200155a905
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s OperateBatchDomainRequestDomainRecordInfo) String() string {
	return dara.Prettify(s)
}

func (s OperateBatchDomainRequestDomainRecordInfo) GoString() string {
	return s.String()
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetDomain() *string {
	return s.Domain
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetLine() *string {
	return s.Line
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetNewRr() *string {
	return s.NewRr
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetNewType() *string {
	return s.NewType
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetNewValue() *string {
	return s.NewValue
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetPriority() *int32 {
	return s.Priority
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetRr() *string {
	return s.Rr
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetTtl() *int32 {
	return s.Ttl
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetType() *string {
	return s.Type
}

func (s *OperateBatchDomainRequestDomainRecordInfo) GetValue() *string {
	return s.Value
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetDomain(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.Domain = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetLine(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.Line = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetNewRr(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.NewRr = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetNewType(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.NewType = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetNewValue(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.NewValue = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetPriority(v int32) *OperateBatchDomainRequestDomainRecordInfo {
	s.Priority = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetRr(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.Rr = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetTtl(v int32) *OperateBatchDomainRequestDomainRecordInfo {
	s.Ttl = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetType(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.Type = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) SetValue(v string) *OperateBatchDomainRequestDomainRecordInfo {
	s.Value = &v
	return s
}

func (s *OperateBatchDomainRequestDomainRecordInfo) Validate() error {
	return dara.Validate(s)
}
