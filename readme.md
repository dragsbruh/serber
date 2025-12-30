<!--markdownlint-disable md013-->

# serber

simple server for APIs that only need these routes:

- `GET /{category}?n={N}`: serve `N` random json files from `category` in `$JSON_DIR/$category/` as array
- `GET /-/{....path}`: (optional) serve `path` subpath from `$IMAGES_DIR/` directory

  said json files and image paths are cached in memory and allat to avoid disk overhead.
  should be fast enough.

schema should be flexible as long as you follow these constraints:

- `JSON_DIR` must contain subdirectories with categories

  ```plaintext
  hug/
    image1.json
    image2.json
  playful/
    image1.json
  ```

  said json files can contain whatever you want, artist name, source image, whatever

- `IMAGES_DIR` is a free-for-all. `/-/{path}` resolves to `$IMAGES_DIR/$path`
