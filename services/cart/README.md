# Cart

This Django application explores GrPc.

Generate protocole buffers:

```bash
python -m grpc_tools.protoc -I./proto --python_out=./products/protos --grpc_python_out=./products/protos ./proto/auth.proto
```
