from django.urls import path
from products import views

app_name = 'products'

urlpatterns = [
    path('call-grpc/', views.call_grpc, name='call-grpc'),
    path('create-user/', views.create_user, name='create-user')
]
