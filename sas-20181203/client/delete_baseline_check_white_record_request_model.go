// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBaselineCheckWhiteRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckIds(v []*int64) *DeleteBaselineCheckWhiteRecordRequest
	GetCheckIds() []*int64
	SetLang(v string) *DeleteBaselineCheckWhiteRecordRequest
	GetLang() *string
	SetRecordIds(v []*int64) *DeleteBaselineCheckWhiteRecordRequest
	GetRecordIds() []*int64
	SetResourceDirectoryAccountId(v int64) *DeleteBaselineCheckWhiteRecordRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *DeleteBaselineCheckWhiteRecordRequest
	GetSource() *string
}

type DeleteBaselineCheckWhiteRecordRequest struct {
	// The list of check item IDs.
	CheckIds []*int64 `json:"CheckIds,omitempty" xml:"CheckIds,omitempty" type:"Repeated"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The list of whitelist record IDs.
	RecordIds []*int64 `json:"RecordIds,omitempty" xml:"RecordIds,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The data source. Valid values:
	//
	// - **default**: host baseline
	//
	// - **agentless**: agentless baseline
	//
	// example:
	//
	// agentless
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s DeleteBaselineCheckWhiteRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteBaselineCheckWhiteRecordRequest) GoString() string {
	return s.String()
}

func (s *DeleteBaselineCheckWhiteRecordRequest) GetCheckIds() []*int64 {
	return s.CheckIds
}

func (s *DeleteBaselineCheckWhiteRecordRequest) GetLang() *string {
	return s.Lang
}

func (s *DeleteBaselineCheckWhiteRecordRequest) GetRecordIds() []*int64 {
	return s.RecordIds
}

func (s *DeleteBaselineCheckWhiteRecordRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteBaselineCheckWhiteRecordRequest) GetSource() *string {
	return s.Source
}

func (s *DeleteBaselineCheckWhiteRecordRequest) SetCheckIds(v []*int64) *DeleteBaselineCheckWhiteRecordRequest {
	s.CheckIds = v
	return s
}

func (s *DeleteBaselineCheckWhiteRecordRequest) SetLang(v string) *DeleteBaselineCheckWhiteRecordRequest {
	s.Lang = &v
	return s
}

func (s *DeleteBaselineCheckWhiteRecordRequest) SetRecordIds(v []*int64) *DeleteBaselineCheckWhiteRecordRequest {
	s.RecordIds = v
	return s
}

func (s *DeleteBaselineCheckWhiteRecordRequest) SetResourceDirectoryAccountId(v int64) *DeleteBaselineCheckWhiteRecordRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteBaselineCheckWhiteRecordRequest) SetSource(v string) *DeleteBaselineCheckWhiteRecordRequest {
	s.Source = &v
	return s
}

func (s *DeleteBaselineCheckWhiteRecordRequest) Validate() error {
	return dara.Validate(s)
}
