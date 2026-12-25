package config

import (
	"testing"

	"github.com/one2nc/cloudlens/internal"
	"github.com/stretchr/testify/assert"
)

func TestMQAliases(t *testing.T) {
	a := NewAliases()
	a.loadDefaultAliases(internal.AWS)
	for _, alias := range []string{"mq", "MQ", "amazonmq", "broker"} {
		res, ok := a.Get(alias)
		assert.True(t, ok, alias)
		assert.Equal(t, internal.LowercaseMQ, res, alias)
	}

	g := NewAliases()
	g.loadDefaultAliases(internal.GCP)
	_, ok := g.Get("mq")
	assert.False(t, ok, "mq is an AWS resource")
}

func TestRDSAliases(t *testing.T) {
	a := NewAliases()
	a.loadDefaultAliases(internal.AWS)
	for _, alias := range []string{"rds", "RDS", "db"} {
		res, ok := a.Get(alias)
		assert.True(t, ok, alias)
		assert.Equal(t, internal.LowercaseRDS, res, alias)
	}

	g := NewAliases()
	g.loadDefaultAliases(internal.GCP)
	_, ok := g.Get("rds")
	assert.False(t, ok, "rds is an AWS resource")
}

func TestRDSBackupAliases(t *testing.T) {
	a := NewAliases()
	a.loadDefaultAliases(internal.AWS)
	for _, alias := range []string{"rds:b", "RDS:B", "rdssnap", "dbbackups"} {
		res, ok := a.Get(alias)
		assert.True(t, ok, alias)
		assert.Equal(t, internal.LowercaseRDSBackup, res, alias)
	}
	res, _ := a.Get("db")
	assert.Equal(t, internal.LowercaseRDS, res, "db still opens the instances")

	g := NewAliases()
	g.loadDefaultAliases(internal.GCP)
	_, ok := g.Get("rds:b")
	assert.False(t, ok, "rds:b is an AWS resource")
}

func TestCloudFrontAliases(t *testing.T) {
	a := NewAliases()
	a.loadDefaultAliases(internal.AWS)
	for _, alias := range []string{"cloudfront", "CLOUDFRONT", "cf", "CF", "cdn", "CDN"} {
		res, ok := a.Get(alias)
		assert.True(t, ok, alias)
		assert.Equal(t, internal.LowercaseCloudFront, res, alias)
	}

	g := NewAliases()
	g.loadDefaultAliases(internal.GCP)
	for _, alias := range []string{"cloudfront", "cf", "cdn"} {
		_, ok := g.Get(alias)
		assert.False(t, ok, "%s is an AWS resource", alias)
	}
}
