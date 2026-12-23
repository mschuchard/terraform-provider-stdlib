### 2.4.2 (Next)
- Return an error in legacy `mod`, `product`, and `replace` data sources for invalid inputs.
- Return an error in legacy `round` data source when the result overflows `int64`.
- Permit unknown values in legacy `insert`, `key_delete`, `keys_delete`, and `replace` data source inputs.
- Preserve integer precision in `mod`, `round`, and `truncate` functions.
- Fix overflow for large values in `median` function.
- Support non-string lists in `repeat` function.
- Fix 64-bit integer bound check in `round` and `truncate`.
- Add overflow check in `factorial` function for input greater than 20.
- Immediately validate input type conversion in `last_element` legacy function.
- Return an error in `exp`, `mean`, and `product` functions when the result overflows `float64`.
- Add check for `combinations` function when the result would overflow.
- Return error in `repeat` function when the result would exceed 1048576 bytes or elements.
- Permit empty string input value for `has_key` and `has_value` functions.

### 2.4.1
- Ensure `transpose` function respects lexicographical ordering.
- Permit unknown values in `flatten_nested_map` input when keys are known.
- Return `unknown` for an unknown dynamically typed parent in `flatten_nested_map`.
- Support `tuple` and `object` types in `empty` function.
- Support `tuple` type in `repeat` function.

### 2.4.0
- Unify state ID for legacy data source functions.
- Add `equal_fold`, `flatten_nested_map`, `mean`, `median`, `strcontains_multiple`, and `transpose` functions.

### 2.3.2
- Fix `last_char` and legacy `last_char` for non-ASCII strings.
- Document behavior for missing keys in legacy `key(s)_delete` data sources.
- Safeguard against panic in legacy `product` and `insert` data sources during state drift.
- Improve state ID schema for legacy data sources.
- Optimize state ID assignment for legacy data sources.

### 2.3.1
- Fix `compare_string` result setting.
- Fix state setting for string parameter in legacy `empty` data source.
- Update legacy `last_char` and `last_element` data sources to be consistent with 2.2.2 update permitting length equality.
- Safeguard legacy `equal_map` and `empty` (map parameter) data sources' state ID with accuracy compromise.

### 2.3.0
- Add `compare_string`, `last_index`, `split_after`, and `truncate` functions.
- Add `even` optional parameter to `round` function.

### 2.2.2
- Update `exp`, `mod`, and `sqrt` functions' input parameter type from `float64` to `number`.
- Update `sqrt` return type to `number`.
- Verify `round` return does not under/overflow.
- Permit `number_of_characters` to be equal to `string` parameter length for `last_char`.
- Permit empty string input value for `cut`.
- `sort_list_number` parameter element type updated from `float32`to `float64`.
- Permit `number_of_elements` to equal length of `list` in `last_element`.

### 2.2.1
- Dynamic input emptiness error message now logs accurate parameter position.
- Fix return type for `coalesce_map` function.
- Optimize `has_value` function logic.
- Modify missing key for `key(s)_delete` function from error to warning.
- Protect against overflows in `combinations` and `factorial` functions.
- Fix input parameter reflection error check in `sqrt` function.
- Improve error messages for invalid input parameters in `combinations` function.
- Validate divisor is not 0 in `mod` function.
- Update `round` function input parameter type from `float64` to `number`.

### 2.2.0
- Rename former `sort_list` to `sort_list_string`.
- Update `repeat` function to also accept string input.
- Add `combinations`, `count`, and `sort_list_number` functions.

### 2.1.1
- Improve unit testing.
- Improve `replace` descriptions and parameter validation.
- Improve `empty` function behavior.
- Optimize function error returns.
- Add experimental `compact_map` function.

### 2.1.0
- Add `coalesce_map`, `compact_map`, `elements_delete`, `factorial`, and `repeat` functions.

### 2.0.3
- Implement `multiple` type custom functions.
- Improve previously implemented custom and data functions.

### 2.0.2
- Implement `map` type custom functions.

### 2.0.1
- Implement `slice` type custom functions.

### 2.0.0
- Implement `string` and `number` type custom functions.

### 1.6.0
- Add `product` and `cut` functions.
- Optimize data source `id` where possible (may cause superficial plan changes to existing states).

### 1.5.1
- Refine attribute error messages.
- Coerce result of `round` function to integer.
- Do not coerce `id` of `min` and `max` functions to integer.

### 1.5.0
- Do not coerce `number` type ID to `string` type ID (may cause superficial plan changes to existing states).
- Add `exp`, `mod`, `round`, and `sqrt` functions.

### 1.4.1
- Add `sorted` parameter to `list_index` function.
- Add `end_index` parameter to `replace` function.
- Fix `end_index` auto-deduction in `replace` function.
- Add config validation to `insert` and `replace` functions.

### 1.4.0
- Add `insert`, `replace`, and `sort_list` functions.

### 1.3.0
- Add `list_index`, `max_number`, `min_number`, `max_string`, and `min_string` functions.

### 1.2.0
- Add `empty`, `compare_list`, and `last_element` functions.

### 1.1.1
- Add `all` parameter to `has_keys` and `has_values`.

### 1.1.0
- Add `num_chars` parameter to `last_char`.
- Add `equal_map`, `keys_delete`, `has_keys`, and `has_values` functions.
- Miscellaneous fixes and improvements to collection functions.

### 1.0.0
- Initial Release
