// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateSQLCatalogProfilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *GenerateSQLCatalogProfilesRequest
	GetDBInstanceId() *string
	SetForce(v bool) *GenerateSQLCatalogProfilesRequest
	GetForce() *bool
	SetRegionId(v string) *GenerateSQLCatalogProfilesRequest
	GetRegionId() *string
	SetTemplateIds(v []*string) *GenerateSQLCatalogProfilesRequest
	GetTemplateIds() []*string
}

type GenerateSQLCatalogProfilesRequest struct {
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
	TemplateIds []*string `json:"TemplateIds,omitempty" xml:"TemplateIds,omitempty" type:"Repeated"`
}

func (s GenerateSQLCatalogProfilesRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateSQLCatalogProfilesRequest) GoString() string {
	return s.String()
}

func (s *GenerateSQLCatalogProfilesRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *GenerateSQLCatalogProfilesRequest) GetForce() *bool {
	return s.Force
}

func (s *GenerateSQLCatalogProfilesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GenerateSQLCatalogProfilesRequest) GetTemplateIds() []*string {
	return s.TemplateIds
}

func (s *GenerateSQLCatalogProfilesRequest) SetDBInstanceId(v string) *GenerateSQLCatalogProfilesRequest {
	s.DBInstanceId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesRequest) SetForce(v bool) *GenerateSQLCatalogProfilesRequest {
	s.Force = &v
	return s
}

func (s *GenerateSQLCatalogProfilesRequest) SetRegionId(v string) *GenerateSQLCatalogProfilesRequest {
	s.RegionId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesRequest) SetTemplateIds(v []*string) *GenerateSQLCatalogProfilesRequest {
	s.TemplateIds = v
	return s
}

func (s *GenerateSQLCatalogProfilesRequest) Validate() error {
	return dara.Validate(s)
}
