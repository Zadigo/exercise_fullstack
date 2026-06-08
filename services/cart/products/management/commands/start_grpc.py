from django.core.management.base import BaseCommand, CommandError
import subprocess
import sys


class Command(BaseCommand):
    help = 'Start the gRPC server'

    def add_arguments(self, parser):
        pass

    def handle(self, *args, **kwargs):
        try:
            subprocess.run(
                [
                    sys.executable,
                    'products/grpcserver.py'
                ],
                check=True
            )
        except subprocess.CalledProcessError as e:
            self.stderr.write(
                self.style.ERROR(
                    f"Error starting gRPC server: {e}"
                )
            )
