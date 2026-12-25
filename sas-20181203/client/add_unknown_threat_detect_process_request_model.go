// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddUnknownThreatDetectProcessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventIdList(v []*int64) *AddUnknownThreatDetectProcessRequest
	GetEventIdList() []*int64
	SetHandleRemark(v string) *AddUnknownThreatDetectProcessRequest
	GetHandleRemark() *string
	SetProcessList(v []*AddUnknownThreatDetectProcessRequestProcessList) *AddUnknownThreatDetectProcessRequest
	GetProcessList() []*AddUnknownThreatDetectProcessRequestProcessList
	SetResourceDirectoryAccountId(v int64) *AddUnknownThreatDetectProcessRequest
	GetResourceDirectoryAccountId() *int64
	SetUuidList(v []*string) *AddUnknownThreatDetectProcessRequest
	GetUuidList() []*string
}

type AddUnknownThreatDetectProcessRequest struct {
	// The list of specified event IDs.
	EventIdList []*int64 `json:"EventIdList,omitempty" xml:"EventIdList,omitempty" type:"Repeated"`
	// The handling remark.
	//
	// example:
	//
	// Confirmed
	HandleRemark *string `json:"HandleRemark,omitempty" xml:"HandleRemark,omitempty"`
	// The process list.
	ProcessList []*AddUnknownThreatDetectProcessRequestProcessList `json:"ProcessList,omitempty" xml:"ProcessList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of UUIDs of the assets to which the process is to be added.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s AddUnknownThreatDetectProcessRequest) String() string {
	return dara.Prettify(s)
}

func (s AddUnknownThreatDetectProcessRequest) GoString() string {
	return s.String()
}

func (s *AddUnknownThreatDetectProcessRequest) GetEventIdList() []*int64 {
	return s.EventIdList
}

func (s *AddUnknownThreatDetectProcessRequest) GetHandleRemark() *string {
	return s.HandleRemark
}

func (s *AddUnknownThreatDetectProcessRequest) GetProcessList() []*AddUnknownThreatDetectProcessRequestProcessList {
	return s.ProcessList
}

func (s *AddUnknownThreatDetectProcessRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddUnknownThreatDetectProcessRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *AddUnknownThreatDetectProcessRequest) SetEventIdList(v []*int64) *AddUnknownThreatDetectProcessRequest {
	s.EventIdList = v
	return s
}

func (s *AddUnknownThreatDetectProcessRequest) SetHandleRemark(v string) *AddUnknownThreatDetectProcessRequest {
	s.HandleRemark = &v
	return s
}

func (s *AddUnknownThreatDetectProcessRequest) SetProcessList(v []*AddUnknownThreatDetectProcessRequestProcessList) *AddUnknownThreatDetectProcessRequest {
	s.ProcessList = v
	return s
}

func (s *AddUnknownThreatDetectProcessRequest) SetResourceDirectoryAccountId(v int64) *AddUnknownThreatDetectProcessRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddUnknownThreatDetectProcessRequest) SetUuidList(v []*string) *AddUnknownThreatDetectProcessRequest {
	s.UuidList = v
	return s
}

func (s *AddUnknownThreatDetectProcessRequest) Validate() error {
	if s.ProcessList != nil {
		for _, item := range s.ProcessList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddUnknownThreatDetectProcessRequestProcessList struct {
	// The MD5 hash of the process.
	//
	// example:
	//
	// e59b63ae983377f131ab20ec0d******
	Md5 *string `json:"Md5,omitempty" xml:"Md5,omitempty"`
	// The process path.
	//
	// example:
	//
	// /bin/rm
	ProcessPath *string `json:"ProcessPath,omitempty" xml:"ProcessPath,omitempty"`
	// The remark.
	//
	// example:
	//
	// 1330
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The SHA-256 hash of the process.
	//
	// example:
	//
	// f204693a7d2ce99d6c4434e550d985ee1c7be7cb5dd9a76094369af0d2******
	Sha256 *string `json:"Sha256,omitempty" xml:"Sha256,omitempty"`
}

func (s AddUnknownThreatDetectProcessRequestProcessList) String() string {
	return dara.Prettify(s)
}

func (s AddUnknownThreatDetectProcessRequestProcessList) GoString() string {
	return s.String()
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) GetMd5() *string {
	return s.Md5
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) GetProcessPath() *string {
	return s.ProcessPath
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) GetRemark() *string {
	return s.Remark
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) GetSha256() *string {
	return s.Sha256
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) SetMd5(v string) *AddUnknownThreatDetectProcessRequestProcessList {
	s.Md5 = &v
	return s
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) SetProcessPath(v string) *AddUnknownThreatDetectProcessRequestProcessList {
	s.ProcessPath = &v
	return s
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) SetRemark(v string) *AddUnknownThreatDetectProcessRequestProcessList {
	s.Remark = &v
	return s
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) SetSha256(v string) *AddUnknownThreatDetectProcessRequestProcessList {
	s.Sha256 = &v
	return s
}

func (s *AddUnknownThreatDetectProcessRequestProcessList) Validate() error {
	return dara.Validate(s)
}
