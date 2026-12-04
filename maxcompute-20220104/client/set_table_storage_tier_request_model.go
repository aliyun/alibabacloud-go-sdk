// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetTableStorageTierRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v []*SetTableStorageTierRequestBody) *SetTableStorageTierRequest
	GetBody() []*SetTableStorageTierRequestBody
}

type SetTableStorageTierRequest struct {
	// The list of tables or partitions for which to set the storage tiers.
	Body []*SetTableStorageTierRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Repeated"`
}

func (s SetTableStorageTierRequest) String() string {
	return dara.Prettify(s)
}

func (s SetTableStorageTierRequest) GoString() string {
	return s.String()
}

func (s *SetTableStorageTierRequest) GetBody() []*SetTableStorageTierRequestBody {
	return s.Body
}

func (s *SetTableStorageTierRequest) SetBody(v []*SetTableStorageTierRequestBody) *SetTableStorageTierRequest {
	s.Body = v
	return s
}

func (s *SetTableStorageTierRequest) Validate() error {
	if s.Body != nil {
		for _, item := range s.Body {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SetTableStorageTierRequestBody struct {
	// The partition expression, in the format of ds=20240101/region=cn. If this parameter is not specified, the operation is performed at the table level.
	//
	// example:
	//
	// ds=20261123/region=cn
	PartitionSpec *string `json:"partitionSpec,omitempty" xml:"partitionSpec,omitempty"`
	// The name of the schema. If this parameter is not specified, the default schema is used.
	//
	// example:
	//
	// sales
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The target storage tier.
	//
	// example:
	//
	// lowfrequency
	StorageTier *string `json:"storageTier,omitempty" xml:"storageTier,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// order_detail
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s SetTableStorageTierRequestBody) String() string {
	return dara.Prettify(s)
}

func (s SetTableStorageTierRequestBody) GoString() string {
	return s.String()
}

func (s *SetTableStorageTierRequestBody) GetPartitionSpec() *string {
	return s.PartitionSpec
}

func (s *SetTableStorageTierRequestBody) GetSchemaName() *string {
	return s.SchemaName
}

func (s *SetTableStorageTierRequestBody) GetStorageTier() *string {
	return s.StorageTier
}

func (s *SetTableStorageTierRequestBody) GetTableName() *string {
	return s.TableName
}

func (s *SetTableStorageTierRequestBody) SetPartitionSpec(v string) *SetTableStorageTierRequestBody {
	s.PartitionSpec = &v
	return s
}

func (s *SetTableStorageTierRequestBody) SetSchemaName(v string) *SetTableStorageTierRequestBody {
	s.SchemaName = &v
	return s
}

func (s *SetTableStorageTierRequestBody) SetStorageTier(v string) *SetTableStorageTierRequestBody {
	s.StorageTier = &v
	return s
}

func (s *SetTableStorageTierRequestBody) SetTableName(v string) *SetTableStorageTierRequestBody {
	s.TableName = &v
	return s
}

func (s *SetTableStorageTierRequestBody) Validate() error {
	return dara.Validate(s)
}
