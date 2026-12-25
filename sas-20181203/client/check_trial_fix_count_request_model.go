// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTrialFixCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInfo(v string) *CheckTrialFixCountRequest
	GetInfo() *string
	SetResourceDirectoryAccountId(v int64) *CheckTrialFixCountRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *CheckTrialFixCountRequest
	GetType() *string
	SetUuids(v []*string) *CheckTrialFixCountRequest
	GetUuids() []*string
	SetVulNames(v []*string) *CheckTrialFixCountRequest
	GetVulNames() []*string
}

type CheckTrialFixCountRequest struct {
	// The information about the vulnerability to be handled. This parameter is in JSON format and includes the following fields:
	//
	// - **name**: The name of the vulnerability.
	//
	// - **uuid**: The UUID of the server where the vulnerability exists.
	//
	// - **tag**: The tag of the vulnerability. Valid values:
	//
	//     - **oval**: Linux software vulnerability
	//
	//     - **system**: Windows system vulnerability
	//
	//     - **cms**: Web-CMS vulnerability
	//
	// > Pass this parameter by using Info or by using a combination of VulNames and Uuids.
	//
	// example:
	//
	// [{\"name\":\"oval:com.redhat.rhsa:def:20192143\",\"uuid\":\"80ee3226-1f96-4da0-a3ed-55c104e2****\",\"tag\":\"oval\"}]
	Info *string `json:"Info,omitempty" xml:"Info,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the vulnerability to be fixed. Valid values:
	//
	// - **cve**: Linux vulnerability
	//
	// - **sys**: Windows vulnerability
	//
	// - **cms**: Web-CMS vulnerability
	//
	// This parameter is required.
	//
	// example:
	//
	// cve
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The list of server UUIDs.
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
	// The collection of vulnerability names.
	VulNames []*string `json:"VulNames,omitempty" xml:"VulNames,omitempty" type:"Repeated"`
}

func (s CheckTrialFixCountRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckTrialFixCountRequest) GoString() string {
	return s.String()
}

func (s *CheckTrialFixCountRequest) GetInfo() *string {
	return s.Info
}

func (s *CheckTrialFixCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CheckTrialFixCountRequest) GetType() *string {
	return s.Type
}

func (s *CheckTrialFixCountRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *CheckTrialFixCountRequest) GetVulNames() []*string {
	return s.VulNames
}

func (s *CheckTrialFixCountRequest) SetInfo(v string) *CheckTrialFixCountRequest {
	s.Info = &v
	return s
}

func (s *CheckTrialFixCountRequest) SetResourceDirectoryAccountId(v int64) *CheckTrialFixCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CheckTrialFixCountRequest) SetType(v string) *CheckTrialFixCountRequest {
	s.Type = &v
	return s
}

func (s *CheckTrialFixCountRequest) SetUuids(v []*string) *CheckTrialFixCountRequest {
	s.Uuids = v
	return s
}

func (s *CheckTrialFixCountRequest) SetVulNames(v []*string) *CheckTrialFixCountRequest {
	s.VulNames = v
	return s
}

func (s *CheckTrialFixCountRequest) Validate() error {
	return dara.Validate(s)
}
