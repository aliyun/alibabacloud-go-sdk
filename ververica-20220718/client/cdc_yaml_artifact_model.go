// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCdcYamlArtifact interface {
	dara.Model
	String() string
	GoString() string
	SetAdditionalDependencies(v []*string) *CdcYamlArtifact
	GetAdditionalDependencies() []*string
	SetCdcYaml(v string) *CdcYamlArtifact
	GetCdcYaml() *string
}

type CdcYamlArtifact struct {
	// The full URL paths of additional dependency files.
	AdditionalDependencies []*string `json:"additionalDependencies,omitempty" xml:"additionalDependencies,omitempty" type:"Repeated"`
	// The code for the data ingestion job.
	//
	// example:
	//
	// source:
	//
	//   type: mysql
	//
	//   name: MySQL Source
	//
	//   host: localhost
	//
	//   port: 3306
	//
	//   username: admin
	//
	//   password: <yourPassword>
	//
	//   tables: mydb.orders
	//
	// sink:
	//
	//   type: paimon
	//
	//   name: Paimon Sink
	//
	//   catalog.properties.metastore: filesystem
	//
	//   catalog.properties.warehouse: /path/warehouse
	CdcYaml *string `json:"cdcYaml,omitempty" xml:"cdcYaml,omitempty"`
}

func (s CdcYamlArtifact) String() string {
	return dara.Prettify(s)
}

func (s CdcYamlArtifact) GoString() string {
	return s.String()
}

func (s *CdcYamlArtifact) GetAdditionalDependencies() []*string {
	return s.AdditionalDependencies
}

func (s *CdcYamlArtifact) GetCdcYaml() *string {
	return s.CdcYaml
}

func (s *CdcYamlArtifact) SetAdditionalDependencies(v []*string) *CdcYamlArtifact {
	s.AdditionalDependencies = v
	return s
}

func (s *CdcYamlArtifact) SetCdcYaml(v string) *CdcYamlArtifact {
	s.CdcYaml = &v
	return s
}

func (s *CdcYamlArtifact) Validate() error {
	return dara.Validate(s)
}
