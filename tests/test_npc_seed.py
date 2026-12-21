from restella_scheduler.generator import _schedule_config


def test_resident_dialogue_does_not_change_schedule_config():
    original = {"dialogue": {"welcome": {"en": "Hello"}}, "slots": []}
    edited = {"dialogue": {"welcome": {"en": "Hello"},
                           "npc_2_1": {"en": "A rumor", "ja": "うわさ"}}, "slots": []}
    assert _schedule_config(original) == _schedule_config(edited)
    assert "npc_2_1" in edited["dialogue"]
