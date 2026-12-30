// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteSparkWarehouseBatchSQLRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAgency(v string) *ExecuteSparkWarehouseBatchSQLRequest
  GetAgency() *string 
  SetDBClusterId(v string) *ExecuteSparkWarehouseBatchSQLRequest
  GetDBClusterId() *string 
  SetExecuteResultLimit(v int64) *ExecuteSparkWarehouseBatchSQLRequest
  GetExecuteResultLimit() *int64 
  SetExecuteTimeLimitInSeconds(v int64) *ExecuteSparkWarehouseBatchSQLRequest
  GetExecuteTimeLimitInSeconds() *int64 
  SetQuery(v string) *ExecuteSparkWarehouseBatchSQLRequest
  GetQuery() *string 
  SetResourceGroupName(v string) *ExecuteSparkWarehouseBatchSQLRequest
  GetResourceGroupName() *string 
  SetRuntimeConfig(v string) *ExecuteSparkWarehouseBatchSQLRequest
  GetRuntimeConfig() *string 
  SetSchema(v string) *ExecuteSparkWarehouseBatchSQLRequest
  GetSchema() *string 
}

type ExecuteSparkWarehouseBatchSQLRequest struct {
  // The client type specified by the customer for the submission. It can be any valid English string, such as Aliyun Dataworks.
  // 
  // example:
  // 
  // Dataworks。
  Agency *string `json:"Agency,omitempty" xml:"Agency,omitempty"`
  // The cluster ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // amv-bp11q28kvl688****
  DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
  // The maximum amount of sampled data to be written to OSS. Unit: MB. Default value: 4096. Because the size of compressed files is difficult to estimate accurately, the actual amount of data written to OSS will be less than the configured value.
  // 
  // example:
  // 
  // 4096
  ExecuteResultLimit *int64 `json:"ExecuteResultLimit,omitempty" xml:"ExecuteResultLimit,omitempty"`
  // The maximum allowed execution duration. Unit: seconds. If a batch of SQL statements fails to be executed successfully for a long time after submission, it is marked as a timeout failure. Default value: 360000, which is equivalent to 100 hours.
  // 
  // example:
  // 
  // 3600000
  ExecuteTimeLimitInSeconds *int64 `json:"ExecuteTimeLimitInSeconds,omitempty" xml:"ExecuteTimeLimitInSeconds,omitempty"`
  // The SQL statements to be executed in batches. Separate multiple SQL statements with semicolons (;). The execution engine executes these SQL statements sequentially in the same session.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // CREATE TABLE user(id INT, name STRING);
  // 
  // INSERT INTO t VALUE(1, \"Bob\");
  // 
  // SELECT 	- FROM t;
  Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
  // The resource group name.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // test
  ResourceGroupName *string `json:"ResourceGroupName,omitempty" xml:"ResourceGroupName,omitempty"`
  // The additional runtime parameters for SQL execution. The input must be a JSON string.
  // 
  // You can specify all runtime SQL configurations documented in the official Apache Spark documentation.
  // 
  // This parameter also includes control parameters for the current API to control the behavior of writing data to OSS. The descriptions are as follows:
  // 
  // ‒ `spark.adb.sqlOutputFormat`: the file format of the data written to OSS. Default value: `CSV`. Valid values: `CSV` and `JSON`.
  // 
  // ‒ `spark.adb.sqlOutputPartitions`: the number of partitions for the SQL results written to OSS. Default value: 1.
  // 
  // ‒ `spark.adb.sqlOutputLocation`: the OSS path to which the data is written. The sampled SQL execution results are written to this path. If this parameter is left empty, the sampled SQL execution results are not written to OSS.
  // 
  // ‒ `spark.adb.sqlIgnorePersistError`: specifies whether to ignore errors that occur when writing sampled results. Default value: `false`. If this parameter is set to `true`, the execution process is not interrupted when the SQL statement is executed successfully but the sampled results fail to be written to OSS.
  // 
  // example:
  // 
  // {
  // 
  //  "OSSURL": "oss://testBucketname/"
  // 
  // }
  RuntimeConfig *string `json:"RuntimeConfig,omitempty" xml:"RuntimeConfig,omitempty"`
  // The database name.
  // 
  // example:
  // 
  // adb_demo
  Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
}

func (s ExecuteSparkWarehouseBatchSQLRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteSparkWarehouseBatchSQLRequest) GoString() string {
  return s.String()
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetAgency() *string  {
  return s.Agency
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetDBClusterId() *string  {
  return s.DBClusterId
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetExecuteResultLimit() *int64  {
  return s.ExecuteResultLimit
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetExecuteTimeLimitInSeconds() *int64  {
  return s.ExecuteTimeLimitInSeconds
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetQuery() *string  {
  return s.Query
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetResourceGroupName() *string  {
  return s.ResourceGroupName
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetRuntimeConfig() *string  {
  return s.RuntimeConfig
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) GetSchema() *string  {
  return s.Schema
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetAgency(v string) *ExecuteSparkWarehouseBatchSQLRequest {
  s.Agency = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetDBClusterId(v string) *ExecuteSparkWarehouseBatchSQLRequest {
  s.DBClusterId = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetExecuteResultLimit(v int64) *ExecuteSparkWarehouseBatchSQLRequest {
  s.ExecuteResultLimit = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetExecuteTimeLimitInSeconds(v int64) *ExecuteSparkWarehouseBatchSQLRequest {
  s.ExecuteTimeLimitInSeconds = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetQuery(v string) *ExecuteSparkWarehouseBatchSQLRequest {
  s.Query = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetResourceGroupName(v string) *ExecuteSparkWarehouseBatchSQLRequest {
  s.ResourceGroupName = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetRuntimeConfig(v string) *ExecuteSparkWarehouseBatchSQLRequest {
  s.RuntimeConfig = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) SetSchema(v string) *ExecuteSparkWarehouseBatchSQLRequest {
  s.Schema = &v
  return s
}

func (s *ExecuteSparkWarehouseBatchSQLRequest) Validate() error {
  return dara.Validate(s)
}

