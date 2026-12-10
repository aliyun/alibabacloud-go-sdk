// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAiCallDetailsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBatchId(v string) *CancelAiCallDetailsRequest
	GetBatchId() *string
	SetDetailIdList(v []*string) *CancelAiCallDetailsRequest
	GetDetailIdList() []*string
	SetEncryptionType(v int64) *CancelAiCallDetailsRequest
	GetEncryptionType() *int64
	SetOwnerId(v int64) *CancelAiCallDetailsRequest
	GetOwnerId() *int64
	SetPhoneNumbers(v []*string) *CancelAiCallDetailsRequest
	GetPhoneNumbers() []*string
	SetResourceOwnerAccount(v string) *CancelAiCallDetailsRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CancelAiCallDetailsRequest
	GetResourceOwnerId() *int64
	SetTaskId(v string) *CancelAiCallDetailsRequest
	GetTaskId() *string
}

type CancelAiCallDetailsRequest struct {
	// The batch ID. This is the batch ID returned when callee data is imported. You can view the batch ID on the **Voice Call Task Management*	- > **Details*	- > **Execution Records*	- page, or obtain the import batch ID returned when you call the [ImportTaskNumberDatas](https://help.aliyun.com/document_detail/2926815.html) operation to import callee data. If DetailIdList is specified, this parameter is invalid.
	//
	// example:
	//
	// 4253331213*****
	BatchId *string `json:"BatchId,omitempty" xml:"BatchId,omitempty"`
	// The list of task detail IDs. If this parameter is specified, it takes precedence, and the BatchId and PhoneNumbers parameters are invalid.
	DetailIdList []*string `json:"DetailIdList,omitempty" xml:"DetailIdList,omitempty" type:"Repeated"`
	// The encryption method. Valid values:
	//
	// - 0: No encryption.
	//
	// - 1: MD5.
	//
	// - 2: SHA256.
	//
	// - 3: SM3.
	//
	// example:
	//
	// 0
	EncryptionType *int64 `json:"EncryptionType,omitempty" xml:"EncryptionType,omitempty"`
	OwnerId        *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The list of phone numbers. To use this parameter, you must specify BatchId. Otherwise, this parameter is considered invalid.
	PhoneNumbers         []*string `json:"PhoneNumbers,omitempty" xml:"PhoneNumbers,omitempty" type:"Repeated"`
	ResourceOwnerAccount *string   `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64    `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The task ID. You can view the task ID on the **Voice Call Task Management*	- page or obtain it by calling the [QueryAiCallTaskPage](https://help.aliyun.com/document_detail/2926799.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 138************
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CancelAiCallDetailsRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelAiCallDetailsRequest) GoString() string {
	return s.String()
}

func (s *CancelAiCallDetailsRequest) GetBatchId() *string {
	return s.BatchId
}

func (s *CancelAiCallDetailsRequest) GetDetailIdList() []*string {
	return s.DetailIdList
}

func (s *CancelAiCallDetailsRequest) GetEncryptionType() *int64 {
	return s.EncryptionType
}

func (s *CancelAiCallDetailsRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CancelAiCallDetailsRequest) GetPhoneNumbers() []*string {
	return s.PhoneNumbers
}

func (s *CancelAiCallDetailsRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CancelAiCallDetailsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CancelAiCallDetailsRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelAiCallDetailsRequest) SetBatchId(v string) *CancelAiCallDetailsRequest {
	s.BatchId = &v
	return s
}

func (s *CancelAiCallDetailsRequest) SetDetailIdList(v []*string) *CancelAiCallDetailsRequest {
	s.DetailIdList = v
	return s
}

func (s *CancelAiCallDetailsRequest) SetEncryptionType(v int64) *CancelAiCallDetailsRequest {
	s.EncryptionType = &v
	return s
}

func (s *CancelAiCallDetailsRequest) SetOwnerId(v int64) *CancelAiCallDetailsRequest {
	s.OwnerId = &v
	return s
}

func (s *CancelAiCallDetailsRequest) SetPhoneNumbers(v []*string) *CancelAiCallDetailsRequest {
	s.PhoneNumbers = v
	return s
}

func (s *CancelAiCallDetailsRequest) SetResourceOwnerAccount(v string) *CancelAiCallDetailsRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CancelAiCallDetailsRequest) SetResourceOwnerId(v int64) *CancelAiCallDetailsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CancelAiCallDetailsRequest) SetTaskId(v string) *CancelAiCallDetailsRequest {
	s.TaskId = &v
	return s
}

func (s *CancelAiCallDetailsRequest) Validate() error {
	return dara.Validate(s)
}
