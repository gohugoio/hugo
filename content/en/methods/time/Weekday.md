---
title: Weekday
description: Returns the day of the week of the given time.Time value.
params:
  functions_and_methods:
    returnType: time.Weekday
    signatures: [TIME.Weekday]
---

## Usage

The `Weekday` method on a [`time.Time`][] value returns the day of the week of the given time as a `time.Weekday` value. When you print a `time.Weekday` value, Hugo renders the English name of the weekday. To get the name as a string, call the `String` method on the `time.Weekday` value. To get the weekday as an integer in the range `[0, 6]`, where `0` is Sunday, pass the `time.Weekday` value to the [`cast.ToInt`][] function.

To get a localized name of the weekday, use the [`time.Format`][] function instead.

## Examples

Converting the `time.Weekday` value to a string:

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Weekday.String }} → Friday
```

Converting the `time.Weekday` value to an integer:

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Weekday | int }} → 5
```

[`cast.ToInt`]: /functions/cast/toint/
[`time.Format`]: /functions/time/format/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
