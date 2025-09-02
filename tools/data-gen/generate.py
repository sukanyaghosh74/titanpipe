import argparse
import os
import numpy as np
from PIL import Image

def generate_images(output_dir, num):
    os.makedirs(output_dir, exist_ok=True)
    for i in range(num):
        arr = (np.random.rand(224, 224, 3) * 255).astype(np.uint8)
        img = Image.fromarray(arr)
        img.save(os.path.join(output_dir, f"img_{i:05d}.png"))

if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument('--output', required=True)
    parser.add_argument('--num', type=int, default=100)
    parser.add_argument('--type', choices=['images', 'text', 'audio'], default='images')
    args = parser.parse_args()

    if args.type == 'images':
        generate_images(args.output, args.num)
    else:
        # TODO: Implement text/audio generation
        print(f"[STUB] {args.type} generation not implemented.")
