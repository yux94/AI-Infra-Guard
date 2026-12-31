// Copyright (c) 2024-2026 Tencent Zhuque Lab. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// Requirement: Any integration or derivative work must explicitly attribute
// Tencent Zhuque Lab (https://github.com/Tencent/AI-Infra-Guard) in its
// documentation or user interface, as detailed in the NOTICE file.

package trpc

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
	"trpc.group/trpc-go/trpc-go"
)

// InitTrpc 初始化trpc-go
func InitTrpc(configPath string) error {
	cleanup := func() {}
	if !fileLoggingEnabled() {
		var err error
		configPath, cleanup, err = configWithoutFileLogger(configPath)
		if err != nil {
			return fmt.Errorf("disable trpc file logger: %w", err)
		}
	}
	defer cleanup()

	// 加载全局配置
	err := trpc.LoadGlobalConfig(configPath)
	if err != nil {
		return err
	}

	// 创建trpc server（这会加载插件、启动admin等）
	_ = trpc.NewServer()

	return nil
}

func fileLoggingEnabled() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("AIG_FILE_LOG")))
	return value != "0" && value != "false" && value != "no" && value != "off"
}

// configWithoutFileLogger loads the normal tRPC config after removing only
// file writers. Console logging remains enabled when AIG_FILE_LOG is disabled.
func configWithoutFileLogger(configPath string) (string, func(), error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return "", func() {}, err
	}
	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return "", func() {}, err
	}
	plugins, ok := config["plugins"].(map[string]interface{})
	if !ok {
		return "", func() {}, fmt.Errorf("missing plugins config")
	}
	logConfig, ok := plugins["log"].(map[string]interface{})
	if !ok {
		return "", func() {}, fmt.Errorf("missing plugins.log config")
	}
	writers, ok := logConfig["default"].([]interface{})
	if !ok {
		return "", func() {}, fmt.Errorf("missing plugins.log.default writers")
	}

	filtered := make([]interface{}, 0, len(writers))
	for _, item := range writers {
		writer, ok := item.(map[string]interface{})
		if ok && strings.EqualFold(fmt.Sprint(writer["writer"]), "file") {
			continue
		}
		filtered = append(filtered, item)
	}
	logConfig["default"] = filtered

	data, err = yaml.Marshal(config)
	if err != nil {
		return "", func() {}, err
	}
	tempFile, err := os.CreateTemp("", "aig-trpc-console-log-*.yaml")
	if err != nil {
		return "", func() {}, err
	}
	name := tempFile.Name()
	if _, err := tempFile.Write(data); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(name)
		return "", func() {}, err
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(name)
		return "", func() {}, err
	}
	return name, func() { _ = os.Remove(name) }, nil
}

// GetTrpcConfig 获取trpc配置
func GetTrpcConfig() *trpc.Config {
	return trpc.GlobalConfig()
}
