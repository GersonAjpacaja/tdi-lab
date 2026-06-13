package test

import (
  "testing"
  "github.com/gruntwork-io/terratest/modules/terraform"
  "github.com/stretchr/testify/assert"
)

func TestSimple(t*testing.T){
  terraformOptions:=&terraform.Options{
    TerraformDir:".",
  }

  defer terraform.Destroy(t,terraformOptions)
  terraform.InitAndApply(t,terraformOptions)
  bucketName:=terraform.Output(t,terraformOptions, "bucket_name")

  assert.Equal(t, "my-test-bucket",bucketName)
}
