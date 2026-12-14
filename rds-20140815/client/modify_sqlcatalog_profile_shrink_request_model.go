// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySQLCatalogProfileShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *ModifySQLCatalogProfileShrinkRequest
	GetDBInstanceId() *string
	SetExpectedProfileVersion(v int64) *ModifySQLCatalogProfileShrinkRequest
	GetExpectedProfileVersion() *int64
	SetManualProfileShrink(v string) *ModifySQLCatalogProfileShrinkRequest
	GetManualProfileShrink() *string
	SetRegionId(v string) *ModifySQLCatalogProfileShrinkRequest
	GetRegionId() *string
	SetTagsShrink(v string) *ModifySQLCatalogProfileShrinkRequest
	GetTagsShrink() *string
	SetTemplateId(v string) *ModifySQLCatalogProfileShrinkRequest
	GetTemplateId() *string
}

type ModifySQLCatalogProfileShrinkRequest struct {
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
	ManualProfileShrink *string `json:"ManualProfile,omitempty" xml:"ManualProfile,omitempty"`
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
	TagsShrink *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The ID of the SQL template.
	//
	// This parameter is required.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s ModifySQLCatalogProfileShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySQLCatalogProfileShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifySQLCatalogProfileShrinkRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifySQLCatalogProfileShrinkRequest) GetExpectedProfileVersion() *int64 {
	return s.ExpectedProfileVersion
}

func (s *ModifySQLCatalogProfileShrinkRequest) GetManualProfileShrink() *string {
	return s.ManualProfileShrink
}

func (s *ModifySQLCatalogProfileShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifySQLCatalogProfileShrinkRequest) GetTagsShrink() *string {
	return s.TagsShrink
}

func (s *ModifySQLCatalogProfileShrinkRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ModifySQLCatalogProfileShrinkRequest) SetDBInstanceId(v string) *ModifySQLCatalogProfileShrinkRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifySQLCatalogProfileShrinkRequest) SetExpectedProfileVersion(v int64) *ModifySQLCatalogProfileShrinkRequest {
	s.ExpectedProfileVersion = &v
	return s
}

func (s *ModifySQLCatalogProfileShrinkRequest) SetManualProfileShrink(v string) *ModifySQLCatalogProfileShrinkRequest {
	s.ManualProfileShrink = &v
	return s
}

func (s *ModifySQLCatalogProfileShrinkRequest) SetRegionId(v string) *ModifySQLCatalogProfileShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *ModifySQLCatalogProfileShrinkRequest) SetTagsShrink(v string) *ModifySQLCatalogProfileShrinkRequest {
	s.TagsShrink = &v
	return s
}

func (s *ModifySQLCatalogProfileShrinkRequest) SetTemplateId(v string) *ModifySQLCatalogProfileShrinkRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifySQLCatalogProfileShrinkRequest) Validate() error {
	return dara.Validate(s)
}
