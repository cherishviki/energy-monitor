# Python script to generate all Go backend files
import os

base = '/home/cherish/ai/project/backend'

def write_go(path, content):
    full = os.path.join(base, path)
    os.makedirs(os.path.dirname(full), exist_ok=True)
    with open(full, 'w') as f:
        f.write(content)
    print(f'  {path}')

# ============ MODEL LAYER ============
write_go('internal/model/user.go', '''package model

import 
