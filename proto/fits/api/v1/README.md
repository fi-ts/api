# API proto definitions
Please add tests for the validation annotations to `go/tests/validation`.

## Extension numbers

All extensions use this API's own numbers: options from `61000`, predefined
validation rules from `9xxxxxxx`. Never copy numbers from other APIs such as
metal-stack/api (options `51000`–`51006`, `52000`, rules `8xxxxxxx`): Go registers
extensions globally by extended message and number, and a binary importing two
packages with the same number panics at startup
(see https://protobuf.dev/reference/go/faq/#namespace-conflict).

