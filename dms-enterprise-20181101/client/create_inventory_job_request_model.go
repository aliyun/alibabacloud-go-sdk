// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateInventoryJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetParam(v string) *CreateInventoryJobRequest
	GetParam() *string
}

type CreateInventoryJobRequest struct {
	// The JSON string of the inventory parameters.
	//
	// | Parameter | Type | Required | Description |
	//
	// |--------|------|------|------|
	//
	// | `instanceIds` | `List<Integer>` | No | The list of instance IDs selected for the inventory. |
	//
	// | `dbIds` | `List<Integer>` | No | The list of database IDs selected for the inventory. |
	//
	// | `tableIds` | `Map<Integer, List<String>>` | No | The list of tables selected for the inventory. The key is the database ID, and the value is the list of table names in the database. |
	//
	// example:
	//
	// {
	//
	//     "instanceIds": [1],
	//
	//     "dbIds": [2],
	//
	//     "tableIds": {
	//
	//         "3": [
	//
	//             "table"
	//
	//         ]
	//
	//     }
	//
	// }
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
}

func (s CreateInventoryJobRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateInventoryJobRequest) GoString() string {
	return s.String()
}

func (s *CreateInventoryJobRequest) GetParam() *string {
	return s.Param
}

func (s *CreateInventoryJobRequest) SetParam(v string) *CreateInventoryJobRequest {
	s.Param = &v
	return s
}

func (s *CreateInventoryJobRequest) Validate() error {
	return dara.Validate(s)
}
