def simplify_path(path: str) -> str:
    """
    Simplify the given absolute path for a Unix-style file system.

    Args:
        path: An absolute path string

    Returns:
        The simplified canonical path

    Time Complexity: O(n) where n is the length of the path
    Space Complexity: O(n) for the stack storage
    """
    # Stack to store valid directory names
    stack = []

    # Split by '/' and filter out empty strings
    components = path.split('/')

    for component in components:
        if component == '' or component == '.':
            # Skip empty components and current directory
            continue
        elif component == '..':
            # Go up one directory if possible
            if stack:
                stack.pop()
        else:
            # Valid directory name
            stack.append(component)

    # Build the simplified path
    return '/' + '/'.join(stack)


def main():
    """Test the simplify_path function with example cases."""
    test_cases = [
        "/home/",
        "/../",
        "/home//foo/",
        "/a/./b/../../c/",
        "/a/../../b/../c//.//",
        "/a//b////c/d//././/..",
        "/...",
        "/.../a/../b/c/../d/./",
    ]

    expected = [
        "/home",
        "/",
        "/home/foo",
        "/c",
        "/c",
        "/a/b/c",
        "/...",
        "/.../b/d",
    ]

    for i, path in enumerate(test_cases):
        result = simplify_path(path)
        status = "✓" if result == expected[i] else "✗"
        print(f"Test {i+1}: {status}")
        print(f"  Input:    {path}")
        print(f"  Output:   {result}")
        print(f"  Expected: {expected[i]}")
        print()


if __name__ == "__main__":
    main()