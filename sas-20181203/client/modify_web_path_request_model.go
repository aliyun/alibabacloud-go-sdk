// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyWebPathRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *ModifyWebPathRequest
	GetConfig() *string
	SetResourceDirectoryAccountId(v int64) *ModifyWebPathRequest
	GetResourceDirectoryAccountId() *int64
	SetTarget(v string) *ModifyWebPathRequest
	GetTarget() *string
	SetType(v string) *ModifyWebPathRequest
	GetType() *string
}

type ModifyWebPathRequest struct {
	// The web path configuration information in JSON format. The JSON string contains the following fields:
	//
	// - **webPathType**: the web path type.
	//
	// - **webPath**: the web path.
	//
	// example:
	//
	// {
	//
	//       "webPathType": "customize",
	//
	//       "webPath": "/root/www****"
	//
	// }
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The asset protected by web directory protection in JSON format. The JSON string contains the following fields:
	//
	// - **target**: the protected asset.
	//
	// - **targetType**: the asset type. Set the value to uuid.
	//
	// - **flag**: the operation type.
	//
	// example:
	//
	// [{"target":"0186127a-d33e-4d0c-94fb-8f25f87bc69f","targetType":"uuid","flag":"add"}]
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The configuration type. Set the value to **web_path**.
	//
	// example:
	//
	// web_path
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyWebPathRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyWebPathRequest) GoString() string {
	return s.String()
}

func (s *ModifyWebPathRequest) GetConfig() *string {
	return s.Config
}

func (s *ModifyWebPathRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyWebPathRequest) GetTarget() *string {
	return s.Target
}

func (s *ModifyWebPathRequest) GetType() *string {
	return s.Type
}

func (s *ModifyWebPathRequest) SetConfig(v string) *ModifyWebPathRequest {
	s.Config = &v
	return s
}

func (s *ModifyWebPathRequest) SetResourceDirectoryAccountId(v int64) *ModifyWebPathRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyWebPathRequest) SetTarget(v string) *ModifyWebPathRequest {
	s.Target = &v
	return s
}

func (s *ModifyWebPathRequest) SetType(v string) *ModifyWebPathRequest {
	s.Type = &v
	return s
}

func (s *ModifyWebPathRequest) Validate() error {
	return dara.Validate(s)
}
