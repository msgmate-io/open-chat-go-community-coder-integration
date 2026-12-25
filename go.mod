module git.msgmate.io/open-chat/open-chat-go-community-coder-integration

go 1.26.0

require (
	git.msgmate.io/open-chat/open-chat-go-integration-interface v0.0.0
	github.com/urfave/cli/v3 v3.11.0
	gorm.io/gorm v1.25.12
)

require (
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	git.msgmate.io/open-chat/open-chat-go-tool-interface v0.0.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5
)

replace git.msgmate.io/open-chat/open-chat-go-integration-interface => ../../go_integration_interface

replace git.msgmate.io/open-chat/open-chat-go-tool-interface => ../../go_tool_interface
