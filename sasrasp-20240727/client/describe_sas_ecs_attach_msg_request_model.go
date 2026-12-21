// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasEcsAttachMsgRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEcsUuID(v string) *DescribeSasEcsAttachMsgRequest
	GetEcsUuID() *string
	SetLang(v string) *DescribeSasEcsAttachMsgRequest
	GetLang() *string
	SetPageNumber(v int64) *DescribeSasEcsAttachMsgRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeSasEcsAttachMsgRequest
	GetPageSize() *int64
}

type DescribeSasEcsAttachMsgRequest struct {
	// The UUID of the ECS asset in Security Center.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	EcsUuID *string `json:"EcsUuID,omitempty" xml:"EcsUuID,omitempty"`
	// The language of the returned information. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// If you do not specify this parameter or specify another value, Chinese is returned.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The page number to query. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page. Valid values: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s DescribeSasEcsAttachMsgRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasEcsAttachMsgRequest) GoString() string {
	return s.String()
}

func (s *DescribeSasEcsAttachMsgRequest) GetEcsUuID() *string {
	return s.EcsUuID
}

func (s *DescribeSasEcsAttachMsgRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSasEcsAttachMsgRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeSasEcsAttachMsgRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeSasEcsAttachMsgRequest) SetEcsUuID(v string) *DescribeSasEcsAttachMsgRequest {
	s.EcsUuID = &v
	return s
}

func (s *DescribeSasEcsAttachMsgRequest) SetLang(v string) *DescribeSasEcsAttachMsgRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSasEcsAttachMsgRequest) SetPageNumber(v int64) *DescribeSasEcsAttachMsgRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSasEcsAttachMsgRequest) SetPageSize(v int64) *DescribeSasEcsAttachMsgRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSasEcsAttachMsgRequest) Validate() error {
	return dara.Validate(s)
}
