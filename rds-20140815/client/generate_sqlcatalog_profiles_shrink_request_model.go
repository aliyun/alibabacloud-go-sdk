// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateSQLCatalogProfilesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *GenerateSQLCatalogProfilesShrinkRequest
	GetDBInstanceId() *string
	SetForce(v bool) *GenerateSQLCatalogProfilesShrinkRequest
	GetForce() *bool
	SetRegionId(v string) *GenerateSQLCatalogProfilesShrinkRequest
	GetRegionId() *string
	SetTemplateIdsShrink(v string) *GenerateSQLCatalogProfilesShrinkRequest
	GetTemplateIdsShrink() *string
}

type GenerateSQLCatalogProfilesShrinkRequest struct {
	// The ID of the ApsaraDB RDS instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to forcibly regenerate existing profiles. Default value: false.
	//
	// example:
	//
	// false
	Force *bool `json:"Force,omitempty" xml:"Force,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The IDs of the templates for which you want to generate profiles. You can specify 1 to 100 template IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"]
	TemplateIdsShrink *string `json:"TemplateIds,omitempty" xml:"TemplateIds,omitempty"`
}

func (s GenerateSQLCatalogProfilesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateSQLCatalogProfilesShrinkRequest) GoString() string {
	return s.String()
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) GetForce() *bool {
	return s.Force
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) GetTemplateIdsShrink() *string {
	return s.TemplateIdsShrink
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) SetDBInstanceId(v string) *GenerateSQLCatalogProfilesShrinkRequest {
	s.DBInstanceId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) SetForce(v bool) *GenerateSQLCatalogProfilesShrinkRequest {
	s.Force = &v
	return s
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) SetRegionId(v string) *GenerateSQLCatalogProfilesShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) SetTemplateIdsShrink(v string) *GenerateSQLCatalogProfilesShrinkRequest {
	s.TemplateIdsShrink = &v
	return s
}

func (s *GenerateSQLCatalogProfilesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
