---
title: Configure imaging
linkTitle: Imaging
description: Configure image processing, including format-specific encoding and metadata extraction.
---

## Usage

The `imaging` key controls how Hugo processes images, encodes them in each format, and extracts their metadata.

## Settings

This is the default configuration:

{{< code-toggle config=imaging />}}

These settings apply to all image formats:

`anchor`
: (`string`) The focal point used when cropping or filling an image. One of `topLeft`, `top`, `topRight`, `left`, `center`, `right`, `bottomLeft`, `bottom`, `bottomRight`, or `smart`. The value is case-insensitive. The `smart` option utilizes the [`muesli/smartcrop`][] package to identify the most interesting area of the image. Default is `smart`.

`bgColor`
: (`string`) The background color used when converting transparent images to formats that do not support transparency, such as PNG to JPEG. This color also fills the empty space created when rotating an image by a non-orthogonal angle if the space is not transparent and a background color is not specified in the processing specification. The value must be a [hexadecimal color][] with 3, 4, 6, or 8 digits, with or without a leading `#`, such as `#ffffff` or `fff`. Hugo does not accept color names such as `white`. Default is `#ffffff`.

`compression`
: {{< deprecated-in 0.163.0 />}}
: Use the format-specific `compression` setting instead, applicable to [AVIF](#compression-1) and [WebP](#compression-2) images.

`exif`
: {{< deprecated-in 0.173.0 />}}
: Use the [`meta`](#meta) setting instead.

`firstFrameOnly`
: {{< new-in 0.168.0 />}}
: (`bool`) Whether to decode and process only the first frame of animated images, producing static images. Enable this setting to reduce memory usage and processing time when you do not need to preserve animations. If the target format does not support animation, such as JPEG, Hugo processes only the first frame regardless of this setting. If processing every frame of an animated image would exceed the available memory, Hugo throws an error recommending this setting. Default is `false`.

`hint`
: {{< deprecated-in 0.163.0 />}}
: Use the format-specific `hint` setting instead, applicable to [AVIF](#hint-1) and [WebP](#hint-2) images.

`quality`
: {{< deprecated-in 0.163.0 />}}
: Use the format-specific `quality` setting instead, applicable to [AVIF](#quality-1), [JPEG](#quality-2), and [WebP](#quality-3) images.

`resampleFilter`
: (`string`) The algorithm used to calculate new pixels when resizing, fitting, or filling an image. Common values include `box`, `lanczos`, `catmullRom`, `mitchellNetravali`, `linear`, and `nearestNeighbor`. The value is case-insensitive. Default is `box`.

  Filter|Description
  :--|:--
  `box`|Simple and fast averaging filter appropriate for downscaling
  `lanczos`|High-quality resampling filter for photographic images yielding sharp results
  `catmullRom`|Sharp cubic filter that is faster than the Lanczos filter while providing similar results
  `mitchellNetravali`|Cubic filter that produces smoother results with fewer ringing artifacts than CatmullRom
  `linear`|Bilinear resampling filter, produces smooth output, faster than cubic filters
  `nearestNeighbor`|Fastest resampling filter, no antialiasing

  Refer to the [source documentation][] for a complete list of available resampling filters. To improve image quality at the expense of performance, experiment with the alternative filters.

`wasmMemoryLimit`
: {{< new-in 0.174.0 />}}
: (`int`) The memory limit, in MiB, of each AVIF and WebP encoder and decoder instance. Expressed as a whole number in the range `[1, 4096]`. Increase this value if processing large images fails with an out-of-memory error. Hugo runs several instances in parallel, so total memory usage can be a multiple of this value. Default is `384`.

### AVIF

{{< new-in 0.162.0 />}}

These settings apply when encoding AVIF images.

> [!NOTE]
> Encoding animated images to AVIF produces a single-frame (static) image. Converting an animated AVIF to another format such as GIF works as expected.

This is the default configuration:

{{< code-toggle config=imaging.avif />}}

`compression`
: {{< new-in 0.163.0 />}}
: (`string`) The encoding strategy. One of `lossy` or `lossless`. Default is `lossy`.

`encoderSpeed`
: (`int`) The encoder speed. Expressed as a whole number in the range `[1, 10]`, equivalent to the `-s` flag for the [`avifenc`][] CLI. Lower numbers reduce file size at the cost of build time. At typical web image sizes, quality is indistinguishable across settings. Values below `5` may cause significantly longer build times. Default is `10`.

`hint`
: {{< new-in 0.163.0 />}}
: (`string`) The content hint. One of `drawing`, `icon`, `photo`, `picture`, or `text`. Hugo uses the `4:2:0` chroma subsampling format with `photo` and `picture`, and `4:4:4` with the remaining options. Default is `photo`.

  Value|Example
  :--|:--
  `drawing`|Hand or line drawing with high-contrast details
  `icon`|Small colorful image
  `photo`|Outdoor photograph with natural lighting
  `picture`|Indoor photograph such as a portrait
  `text`|Image that is primarily text

`quality`
: {{< new-in 0.163.0 />}}
: (`int`) The visual fidelity when using `lossy` compression. Expressed as a whole number in the range `[1, 100]`. Lower numbers prioritize smaller file size, while higher numbers prioritize visual clarity. Quality values are encoder-specific and not directly comparable across formats. For example, a value of `60` for AVIF is perceptually similar to a value of `75` for JPEG. Default is `60`.

> [!TIP]
> When exporting HDR AVIF images from Lightroom, in the Export dialog under File Settings, uncheck Maximize Compatibility to improve Hugo's AVIF decoding speed.

### JPEG

{{< new-in 0.163.0 />}}

These settings apply when encoding JPEG images.

This is the default configuration:

{{< code-toggle config=imaging.jpeg />}}

`quality`
: (`int`) The visual fidelity. Expressed as a whole number in the range `[1, 100]`. Lower numbers prioritize smaller file size, while higher numbers prioritize visual clarity. Default is `75`.

### WebP

{{< new-in 0.155.0 />}}

These settings apply when encoding WebP images.

This is the default configuration:

{{< code-toggle config=imaging.webp />}}

`compression`
: {{< new-in 0.163.0 />}}
: (`string`) The encoding strategy. One of `lossy` or `lossless`. Default is `lossy`.

`hint`
: (`string`) The content hint, equivalent to the `-preset` flag for the [`cwebp`][] CLI. One of `drawing`, `icon`, `photo`, `picture`, or `text`. Default is `photo`.

  Value|Example
  :--|:--
  `drawing`|Hand or line drawing with high-contrast details
  `icon`|Small colorful image
  `photo`|Outdoor photograph with natural lighting
  `picture`|Indoor photograph such as a portrait
  `text`|Image that is primarily text

`method`
: (`int`) The effort level of the compression algorithm. Expressed as a whole number in the range `[0, 6]`, equivalent to the `-m` flag for the [`cwebp`][] CLI. Lower numbers prioritize processing speed, while higher numbers prioritize compression efficiency and image quality. Default is `2`.

`quality`
: {{< new-in 0.163.0 />}}
: (`int`) The visual fidelity when using `lossy` compression. Expressed as a whole number in the range `[1, 100]`. Lower numbers prioritize smaller file size, while higher numbers prioritize visual clarity. Default is `75`.

`useSharpYuv`
: (`bool`) Whether to use sharp RGB-to-YUV conversion, equivalent to the `-sharp_yuv` flag for the [`cwebp`][] CLI. Enabling this prioritizes image sharpness at the expense of processing speed. Default is `false`.

### Meta

{{< new-in 0.155.0 />}}

These settings control how Hugo extracts and filters metadata when using the [`Meta`][] method, helping you balance data granularity with build performance.

This is the default configuration:

{{< code-toggle config=imaging.meta />}}

`fields`
: (`[]string`) A [glob slice](g) matching the fields to include when extracting metadata. Set to `['**']` to include all fields. If you set an empty slice, Hugo uses the default value.

  To improve performance and decrease cache size, the default value excludes fields whose names contain `ColorSpace`, `Contrast`, `Exif`, `ExposureBias`, `ExposureMode`, `ExposureProgram`, `Flash`, `GPS`, `JPEG`, `Metering`, `Resolution`, `Saturation`, `Sensing`, `Sharp`, or `WhiteBalance`.

`sources`
: (`[]string`) The metadata sources to include, one or more of `exif`, `iptc`, or `xmp`. By default, Hugo excludes XMP metadata to improve performance.

[`Meta`]: /methods/resource/meta/
[`avifenc`]: https://github.com/aomediacodec/libavif
[`cwebp`]: https://developers.google.com/speed/webp/docs/cwebp
[`muesli/smartcrop`]: https://github.com/muesli/smartcrop
[hexadecimal color]: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Values/hex-color
[source documentation]: https://github.com/disintegration/imaging#image-resizing
