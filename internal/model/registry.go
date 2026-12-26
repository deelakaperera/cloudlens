package model

import (
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/dao"
	"github.com/one2nc/cloudlens/internal/render"
)

var Registry = map[string]ResourceMeta{
	internal.LowercaseEc2: {
		DAO:      &dao.EC2{},
		Renderer: &render.EC2{},
	},
	internal.LowercaseS3: {
		DAO:      &dao.S3{},
		Renderer: &render.S3{},
	},
	internal.LowercaseSg: {
		DAO:      &dao.SG{},
		Renderer: &render.SG{},
	},
	internal.StorageObject: {
		DAO:      &dao.SBObj{},
		Renderer: &render.SOBJ{},
	},
	internal.Object: {
		DAO:      &dao.BObj{},
		Renderer: &render.BObj{},
	},
	internal.LowercaseIamUser: {
		DAO:      &dao.IAMU{},
		Renderer: &render.IAMU{},
	},
	internal.LowercaseIamGroup: {
		DAO:      &dao.IAMUG{},
		Renderer: &render.IAMUG{},
	},
	internal.LowercaseIamRole: {
		DAO:      &dao.IamRole{},
		Renderer: &render.IamRole{},
	},
	internal.UserPolicy: {
		DAO:      &dao.IAMUP{},
		Renderer: &render.IamUserPloicy{},
	},
	internal.LowercaseEBS: {
		DAO:      &dao.EBS{},
		Renderer: &render.EBS{},
	},
	internal.UserGroupPolicy: {
		DAO:      &dao.IAMUGP{},
		Renderer: &render.IamUserGroupPloicy{},
	},
	internal.RolePolicy: {
		DAO:      &dao.IamRolePloicy{},
		Renderer: &render.IamRolePloicy{},
	},
	internal.LowercaseIamPolicy: {
		DAO:      &dao.IamPolicy{},
		Renderer: &render.IamPolicy{},
	},
	// The Enter page of a policy: a describe target only, so it has no alias.
	internal.PolicyDocument: {
		DAO:      &dao.IamPolicyDocument{},
		Renderer: &render.IamPolicy{},
	},
	// The Enter page of a role: a describe target only, so it has no alias.
	internal.RolePermissions: {
		DAO:      &dao.IamRolePermissions{},
		Renderer: &render.IamRole{},
	},
	internal.GroupUsers: {
		DAO:      &dao.IamGroupUser{},
		Renderer: &render.IamGroupUser{},
	},
	internal.LowercaseEc2Snapshot: {
		DAO:      &dao.EC2S{},
		Renderer: &render.EC2S{},
	},
	internal.LowercaseEc2Image: {
		DAO:      &dao.EC2I{},
		Renderer: &render.EC2I{},
	},
	internal.LowercaseSQS: {
		DAO:      &dao.SQS{},
		Renderer: &render.SQS{},
	},
	internal.LowercaseVPC: {
		DAO:      &dao.VPC{},
		Renderer: &render.VPC{},
	},
	internal.LowercaseSubnet: {
		DAO:      &dao.Subnet{},
		Renderer: &render.Subnet{},
	},
	internal.LowercaseLamda: {
		DAO:      &dao.Lambda{},
		Renderer: &render.Lambda{},
	},
	internal.LowercaseMQ: {
		DAO:      &dao.MQ{},
		Renderer: &render.MQ{},
	},
	internal.LowercaseRDS: {
		DAO:      &dao.RDS{},
		Renderer: &render.RDS{},
	},
	internal.LowercaseRDSBackup: {
		DAO:      &dao.RDSBackup{},
		Renderer: &render.RDSBackup{},
	},
	internal.LowercaseCloudFront: {
		DAO:      &dao.CloudFront{},
		Renderer: &render.CloudFront{},
	},
	internal.LowercaseEKS: {
		DAO:      &dao.EKS{},
		Renderer: &render.EKS{},
	},
	internal.LowercaseEKSNodegroup: {
		DAO:      &dao.EKSNodegroup{},
		Renderer: &render.EKSNodegroup{},
	},
	internal.LowercaseEcsCluster: {
		DAO:      &dao.ECSClusters{},
		Renderer: &render.EcsClusters{},
	},
	internal.LowercaseEcsServices: {
		DAO:      &dao.ECSServices{},
		Renderer: &render.EcsServices{},
	},
	internal.LowercaseEcsTasks: {
		DAO:      &dao.ECSTasks{},
		Renderer: &render.EcsTasks{},
	},
	internal.LowercaseEcsContainer: {
		DAO:      &dao.ECSContainers{},
		Renderer: &render.EcsContainers{},
	},
	internal.LowercaseStorage: {
		DAO:      &dao.Storage{},
		Renderer: &render.Storage{},
	},
	internal.LowerVmInstance: {
		DAO:      &dao.VM{},
		Renderer: &render.VM{},
	},
	internal.LowerDisk: {
		DAO:      &dao.Disk{},
		Renderer: &render.Disk{},
	},
	internal.LowerVmSnapshot: {
		DAO:      &dao.VMS{},
		Renderer: &render.VMS{},
	},
	internal.LowerVmImage: {
		DAO:      &dao.VMI{},
		Renderer: &render.VMI{},
	},
}
