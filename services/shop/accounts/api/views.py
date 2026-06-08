from rest_framework.generics import GenericAPIView
from accounts.api.serializers import SignupSerializer
from rest_framework.response import Response


class SignupApi(GenericAPIView):
    serializer_class = SignupSerializer

    def get_serializer(self, *args, **kwargs) -> SignupSerializer:
        return super().get_serializer(*args, **kwargs)

    def post(self, request):
        serializer = self.get_serializer(data=request.data)
        if serializer.is_valid():
            serializer.save()
            return Response({"message": "Signup successful"}, status=201)
        return Response(serializer.errors, status=400)
