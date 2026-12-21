from restella_launcher.bsx_export import Item, _item_entry, ExportError
import pytest

def test_shop_item_record():
    b = _item_entry(Item(7, "Test", "Description", "Hello", 1234, True))
    assert len(b) == 171
    assert b[0] == 7 and b[23] == 0x79
    assert b[132:144] == b"000000001234"
    assert b[144] == 0
    with pytest.raises(ExportError):
        _item_entry(Item(7, "Test", "", "", 10**12))
