import sys
sys.path.insert(0, '.')
from services.trainer import train_all
import traceback
try:
    result = train_all()
    print('Training results:', result)
except Exception as e:
    print('Error:', e)
    traceback.print_exc()
