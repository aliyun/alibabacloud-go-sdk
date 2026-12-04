// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetTableStorageTierResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*SetTableStorageTierResponseBodyData) *SetTableStorageTierResponseBody
	GetData() []*SetTableStorageTierResponseBodyData
	SetErrorCode(v string) *SetTableStorageTierResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *SetTableStorageTierResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *SetTableStorageTierResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *SetTableStorageTierResponseBody
	GetRequestId() *string
}

type SetTableStorageTierResponseBody struct {
	// The list of tables or partitions for which the storage tier configuration failed. An empty list is returned if all operations succeed.
	Data []*SetTableStorageTierResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SetTableStorageTierResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetTableStorageTierResponseBody) GoString() string {
	return s.String()
}

func (s *SetTableStorageTierResponseBody) GetData() []*SetTableStorageTierResponseBodyData {
	return s.Data
}

func (s *SetTableStorageTierResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SetTableStorageTierResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *SetTableStorageTierResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *SetTableStorageTierResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetTableStorageTierResponseBody) SetData(v []*SetTableStorageTierResponseBodyData) *SetTableStorageTierResponseBody {
	s.Data = v
	return s
}

func (s *SetTableStorageTierResponseBody) SetErrorCode(v string) *SetTableStorageTierResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SetTableStorageTierResponseBody) SetErrorMsg(v string) *SetTableStorageTierResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *SetTableStorageTierResponseBody) SetHttpCode(v int32) *SetTableStorageTierResponseBody {
	s.HttpCode = &v
	return s
}

func (s *SetTableStorageTierResponseBody) SetRequestId(v string) *SetTableStorageTierResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetTableStorageTierResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SetTableStorageTierResponseBodyData struct {
	// The cause of the failure.
	//
	// example:
	//
	// The specified partition does not exist.
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The partition expression.
	//
	// example:
	//
	// ds=20261123/region=cn
	PartitionSpec *string `json:"partitionSpec,omitempty" xml:"partitionSpec,omitempty"`
	// The name of the schema.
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

func (s SetTableStorageTierResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SetTableStorageTierResponseBodyData) GoString() string {
	return s.String()
}

func (s *SetTableStorageTierResponseBodyData) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *SetTableStorageTierResponseBodyData) GetPartitionSpec() *string {
	return s.PartitionSpec
}

func (s *SetTableStorageTierResponseBodyData) GetSchemaName() *string {
	return s.SchemaName
}

func (s *SetTableStorageTierResponseBodyData) GetStorageTier() *string {
	return s.StorageTier
}

func (s *SetTableStorageTierResponseBodyData) GetTableName() *string {
	return s.TableName
}

func (s *SetTableStorageTierResponseBodyData) SetErrorMessage(v string) *SetTableStorageTierResponseBodyData {
	s.ErrorMessage = &v
	return s
}

func (s *SetTableStorageTierResponseBodyData) SetPartitionSpec(v string) *SetTableStorageTierResponseBodyData {
	s.PartitionSpec = &v
	return s
}

func (s *SetTableStorageTierResponseBodyData) SetSchemaName(v string) *SetTableStorageTierResponseBodyData {
	s.SchemaName = &v
	return s
}

func (s *SetTableStorageTierResponseBodyData) SetStorageTier(v string) *SetTableStorageTierResponseBodyData {
	s.StorageTier = &v
	return s
}

func (s *SetTableStorageTierResponseBodyData) SetTableName(v string) *SetTableStorageTierResponseBodyData {
	s.TableName = &v
	return s
}

func (s *SetTableStorageTierResponseBodyData) Validate() error {
	return dara.Validate(s)
}
