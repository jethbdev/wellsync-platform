.PHONY: swagger
swagger:
	go run github.com/swaggo/swag/cmd/swag@latest init -g main.go \
		-d ./cmd,./internal/access,./internal/auth,./internal/config,./internal/conversation,./internal/notification,./internal/project,./internal/testcase,./internal/testrun,./internal/testsuite,./internal/user \
		-o ./cmd/docs
