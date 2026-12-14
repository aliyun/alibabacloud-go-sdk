// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySQLCatalogProfileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *ModifySQLCatalogProfileRequest
	GetDBInstanceId() *string
	SetExpectedProfileVersion(v int64) *ModifySQLCatalogProfileRequest
	GetExpectedProfileVersion() *int64
	SetManualProfile(v map[string]interface{}) *ModifySQLCatalogProfileRequest
	GetManualProfile() map[string]interface{}
	SetRegionId(v string) *ModifySQLCatalogProfileRequest
	GetRegionId() *string
	SetTags(v []*string) *ModifySQLCatalogProfileRequest
	GetTags() []*string
	SetTemplateId(v string) *ModifySQLCatalogProfileRequest
	GetTemplateId() *string
}

type ModifySQLCatalogProfileRequest struct {
	// The RDS instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The profile version that was read, which is used for concurrent update checks.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ExpectedProfileVersion *int64 `json:"ExpectedProfileVersion,omitempty" xml:"ExpectedProfileVersion,omitempty"`
	// The manually confirmed or revised profile fields. Pass an empty object to clear the manual profile.
	//
	// This parameter is required.
	//
	// example:
	//
	// {}
	ManualProfile map[string]interface{} `json:"ManualProfile,omitempty" xml:"ManualProfile,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The tags of the template. A maximum of 20 tags are allowed. Pass an empty array to clear the tags.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["example"]
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The ID of the SQL template.
	//
	// This parameter is required.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s ModifySQLCatalogProfileRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySQLCatalogProfileRequest) GoString() string {
	return s.String()
}

func (s *ModifySQLCatalogProfileRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifySQLCatalogProfileRequest) GetExpectedProfileVersion() *int64 {
	return s.ExpectedProfileVersion
}

func (s *ModifySQLCatalogProfileRequest) GetManualProfile() map[string]interface{} {
	return s.ManualProfile
}

func (s *ModifySQLCatalogProfileRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifySQLCatalogProfileRequest) GetTags() []*string {
	return s.Tags
}

func (s *ModifySQLCatalogProfileRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ModifySQLCatalogProfileRequest) SetDBInstanceId(v string) *ModifySQLCatalogProfileRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifySQLCatalogProfileRequest) SetExpectedProfileVersion(v int64) *ModifySQLCatalogProfileRequest {
	s.ExpectedProfileVersion = &v
	return s
}

func (s *ModifySQLCatalogProfileRequest) SetManualProfile(v map[string]interface{}) *ModifySQLCatalogProfileRequest {
	s.ManualProfile = v
	return s
}

func (s *ModifySQLCatalogProfileRequest) SetRegionId(v string) *ModifySQLCatalogProfileRequest {
	s.RegionId = &v
	return s
}

func (s *ModifySQLCatalogProfileRequest) SetTags(v []*string) *ModifySQLCatalogProfileRequest {
	s.Tags = v
	return s
}

func (s *ModifySQLCatalogProfileRequest) SetTemplateId(v string) *ModifySQLCatalogProfileRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifySQLCatalogProfileRequest) Validate() error {
	return dara.Validate(s)
}
