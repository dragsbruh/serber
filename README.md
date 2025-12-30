<!--markdownlint-disable md013-->

# serber

simple server for image/artwork/etc APIs where a post object can be represented with these constraints:

```jsonc
// `post` object
{
  "id": "string", // id of post
  "source": "string", // (optional) where this image was sourced from (x.com url, artist url, etc)
  "authorName": "string", // (optional) author/artist name for this post
  "images": [
    {
      "src": "string", // link to full resolution image/file
      "thumb": "string", // (optional) link to thumbnail
      "size": "number", // (optional) file size of `src`
      "resolution": {
        // (optional) width and height of image/video
        "width": "number",
        "height": "number",
      },
    },
  ],
}
```

- each category can have multiple posts, each post can have one source, one author and multiple images.
- id must be universally unique across all categories.

## usage

### api endpoints

- `GET /api/v1/`:

  **returns:** map of categories with total number of items in them

- `GET /api/v1/{category}?n={N}`:

  **where:**
  - `category` is name of category
  - `1` <= `N` <= `$MAX_COUNT`, if not provided `N` = `$DEFAULT_COUNT`
    where `MAX_COUNT` and `DEFAULT_COUNT` are configured in server config.

  **returns:** array of `N` random `post` objects in `category`

- `GET /api/v1/res/{id}`:

  **where:**
  - `id` is `post.id` of the `post` object to get the image of

  **returns:** first image in post's resource subdirectory.

- `GET /api/v1/res/{id}/{N}`:

  **where:**
  - `id` is `post.id` of the `post` object to get the image of
  - `N` is zero-based index of file in post's resource directory.

  **returns:** `N`th image in post's resource subdirectory.

**notes:**

- category name cannot be `res` for obvious reasons above. it will be silently ignored.

- if server catches a user error status code it will return `error` object:

  ```jsonc
  {
    "error": "string", // error message
  }
  ```

- any other endpoint will 404. to customize static directory
  and stuff please use behind a reverse proxy like caddy.

- duplicate ids have undefined behavior. most probably the last
  id seen gets precedence. but just dont have them, use a prefix
  for categories or something if youd like.

- if a resource endpoint is requested but `IMAGES_DIR` (see [server config](#server-configuration))
  is unset, it will `403` with `error` object.

- any additional json properties will be ignored and not sent
  to client. but you can have them in your json files, for storing
  additional information or something.

- empty categories and resource folders are skipped.

### server configuration

configuration is done via environment variables.

- `ADDR`: server address

  eg: `:80`

- `JSON_DIR`: contains subdirectories which are _categories_ which
  contain individual json files (each file is `post` object)

  ```plaintext
  $JSON_DIR/
    happy/
      post-1.json
      post-2.json
    sad/
      post-3.json
      post-4.json
  ```

- `IMAGES_DIR`: (optional) contains subdirectories which are _categories_
  which further contain subdirectories which are _posts_ which contain files.
  this might appear weird since `/api/v1/res/...` does not take category,
  but this is only for organization since a directory with bunch of random ids
  is less maintainable than a directory with category directories with a bunch of ids.

  ```plaintext
  $IMAGES_DIR/
    happy/
      1/
        00.png
        01.jpg
      2/
        00.webp
        01.png
      3/
        00.gif
        01.jpeg
      4/
        00.gif
        01.bmp
  ```

  the file format doesnt really matter, these are lexicographically sorted and must
  somehow retain their position as specified in the post's `images` section.

  this weird layout is chosen because posts can have multiple images.

- `MAX_COUNT`: (optional, default=`30`) maximum number for `N` per request.

- `DEFAULT_COUNT`: (optional, default=`15`) default number of posts if `N` isnt provided.

## license

under [BSD-2-Clause](./LICENSE)
