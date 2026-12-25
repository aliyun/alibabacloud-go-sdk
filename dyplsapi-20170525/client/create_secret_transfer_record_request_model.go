// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSecretTransferRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLastPartnerKey(v string) *CreateSecretTransferRecordRequest
	GetLastPartnerKey() *string
	SetNumberList(v string) *CreateSecretTransferRecordRequest
	GetNumberList() *string
	SetOriginPartnerKey(v string) *CreateSecretTransferRecordRequest
	GetOriginPartnerKey() *string
}

type CreateSecretTransferRecordRequest struct {
	// The key of the new number pool after migration.
	//
	// example:
	//
	// FC111111
	LastPartnerKey *string `json:"LastPartnerKey,omitempty" xml:"LastPartnerKey,omitempty"`
	// The numbers to migrate. You can specify a single number or multiple numbers. A maximum of 500 numbers can be migrated at a time. Separate multiple numbers with line breaks.
	//
	// example:
	//
	// 198xxxxxxxx
	//
	// 138xxxxxxx
	NumberList *string `json:"NumberList,omitempty" xml:"NumberList,omitempty"`
	// The key of the original number pool to be migrated.
	//
	// example:
	//
	// FC123456
	OriginPartnerKey *string `json:"OriginPartnerKey,omitempty" xml:"OriginPartnerKey,omitempty"`
}

func (s CreateSecretTransferRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSecretTransferRecordRequest) GoString() string {
	return s.String()
}

func (s *CreateSecretTransferRecordRequest) GetLastPartnerKey() *string {
	return s.LastPartnerKey
}

func (s *CreateSecretTransferRecordRequest) GetNumberList() *string {
	return s.NumberList
}

func (s *CreateSecretTransferRecordRequest) GetOriginPartnerKey() *string {
	return s.OriginPartnerKey
}

func (s *CreateSecretTransferRecordRequest) SetLastPartnerKey(v string) *CreateSecretTransferRecordRequest {
	s.LastPartnerKey = &v
	return s
}

func (s *CreateSecretTransferRecordRequest) SetNumberList(v string) *CreateSecretTransferRecordRequest {
	s.NumberList = &v
	return s
}

func (s *CreateSecretTransferRecordRequest) SetOriginPartnerKey(v string) *CreateSecretTransferRecordRequest {
	s.OriginPartnerKey = &v
	return s
}

func (s *CreateSecretTransferRecordRequest) Validate() error {
	return dara.Validate(s)
}
