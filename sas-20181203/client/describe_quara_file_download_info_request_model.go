// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeQuaraFileDownloadInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *DescribeQuaraFileDownloadInfoRequest
	GetFrom() *string
	SetQuaraFileId(v int32) *DescribeQuaraFileDownloadInfoRequest
	GetQuaraFileId() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeQuaraFileDownloadInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeQuaraFileDownloadInfoRequest struct {
	// The source identifier of the request. Set the value to sas.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The ID of the quarantined file. If you do not specify this parameter, calling the RollbackSuspEventQuaraFile operation does not cancel the quarantine of the file in the quarantine box, which means the call does not take effect. You can call the [DescribeSuspEventQuaraFiles](~~DescribeSuspEventQuaraFiles~~) operation to obtain the ID of the quarantined file, which is the value of the Id parameter. The QuaraFileId parameter depends on the following prerequisites: (1) The Security Center agent is installed on the ECS instance and is online. (2) The agent detects a malicious file and generates a security alert. (3) The alert is quarantined by calling the HandleSecurityEvents operation with the OperationCode parameter set to quara. (4) The QuaraFileId is obtained by calling the DescribeSuspEventQuaraFiles operation. Note: This parameter is actually required. If it is not provided, the API returns error code -101 (400) with the message "The ID of the file to roll back is not provided."
	//
	// example:
	//
	// 123
	QuaraFileId                *int32 `json:"QuaraFileId,omitempty" xml:"QuaraFileId,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeQuaraFileDownloadInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeQuaraFileDownloadInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeQuaraFileDownloadInfoRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeQuaraFileDownloadInfoRequest) GetQuaraFileId() *int32 {
	return s.QuaraFileId
}

func (s *DescribeQuaraFileDownloadInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeQuaraFileDownloadInfoRequest) SetFrom(v string) *DescribeQuaraFileDownloadInfoRequest {
	s.From = &v
	return s
}

func (s *DescribeQuaraFileDownloadInfoRequest) SetQuaraFileId(v int32) *DescribeQuaraFileDownloadInfoRequest {
	s.QuaraFileId = &v
	return s
}

func (s *DescribeQuaraFileDownloadInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeQuaraFileDownloadInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeQuaraFileDownloadInfoRequest) Validate() error {
	return dara.Validate(s)
}
