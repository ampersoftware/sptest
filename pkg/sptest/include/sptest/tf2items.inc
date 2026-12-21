/**
 * sptest fake of the TF2Items extension (tf2items.inc).
 *
 * Include it in a test file after the plugin. The real tf2items.inc must be
 * on the include path (through "includes" in sptest.json), since the plugin
 * compiles against it:
 *
 *     #include "myplugin.sp"
 *     #include <sptest>
 *     #include <sptest/tf2items>
 *
 * Items are real handles (delete and CloseHandle work), and the "TF2Items"
 * library exists. TF2Items_GiveNamedItem creates and spawns the item's entity
 * with its definition index, quality, level and owner set, but does not equip
 * it: EquipPlayerWeapon does that, in the slot SPTest_DefineItem gives. The
 * TF2Items_OnGiveNamedItem forwards are the game's to fire, so they do not
 * run; a test calls the plugin's forward itself to test it.
 */

#if defined _sptest_tf2items_included
    #endinput
#endif
#define _sptest_tf2items_included

#include <sptest>
#include <tf2items>

#define SPTEST_TF2ITEMS_MAX_ATTRIBUTES 16

enum struct SptestTF2Item
{
    int   flags;
    char  classname[64];
    int   itemIndex;
    int   quality;
    int   level;
    int   numAttributes;
    int   attributeIds[SPTEST_TF2ITEMS_MAX_ATTRIBUTES];
    float attributeValues[SPTEST_TF2ITEMS_MAX_ATTRIBUTES];
}

enum struct SptestTF2GivenAttribute
{
    int   entity;
    int   attribute;
    float value;
}

/** The attributes of every item given, with the entity it became. */
static ArrayList g_SptestTF2ItemsGiven;

/* ---------------------------------------------------------- for tests -- */

/**
 * Reads the value an item given with TF2Items_GiveNamedItem set for an
 * attribute (by definition index) on the entity it became.
 *
 * @return              Whether the item had the attribute.
 */
stock bool       TF2ItemsFake_GetAttribute(int entity, int attribute, float &value)
{
    SptestTF2GivenAttribute given;
    for (int i = 0; i < g_SptestTF2ItemsGiven.Length; i++)
    {
        g_SptestTF2ItemsGiven.GetArray(i, given);
        if (given.entity == entity && given.attribute == attribute)
        {
            value = given.value;
            return true;
        }
    }
    return false;
}

/* ---------------------------------------------------------- internals -- */

/** Copies the item behind handle into item, raising an error for a bad handle. */
static void SptestTF2Items_Read(Handle handle, SptestTF2Item item)
{
    if (handle == null)
    {
        ThrowError("TF2Items: invalid item handle");
    }
    view_as<ArrayList>(handle).GetArray(0, item);
}

static void SptestTF2Items_Write(Handle handle, SptestTF2Item item)
{
    view_as<ArrayList>(handle).SetArray(0, item);
}

static int SptestTF2Items_Slot(int slot)
{
    if (slot < 0 || slot >= SPTEST_TF2ITEMS_MAX_ATTRIBUTES)
    {
        ThrowError("TF2Items: attribute slot %d is out of range (0-%d)", slot, SPTEST_TF2ITEMS_MAX_ATTRIBUTES - 1);
    }
    return slot;
}

static Handle SptestTF2Items_CreateItem(int flags)
{
    SptestTF2Item item;
    item.flags       = flags;
    ArrayList handle = new ArrayList(sizeof(SptestTF2Item));
    handle.PushArray(item);
    return handle;
}

static void SptestTF2Items_SetFlags(Handle handle, int flags)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    item.flags = flags;
    SptestTF2Items_Write(handle, item);
}

static void SptestTF2Items_SetClassname(Handle handle, char[] classname)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    strcopy(item.classname, sizeof(item.classname), classname);
    SptestTF2Items_Write(handle, item);
}

static void SptestTF2Items_SetItemIndex(Handle handle, int itemDefIndex)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    item.itemIndex = itemDefIndex;
    SptestTF2Items_Write(handle, item);
}

static void SptestTF2Items_SetQuality(Handle handle, int quality)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    item.quality = quality;
    SptestTF2Items_Write(handle, item);
}

static void SptestTF2Items_SetLevel(Handle handle, int level)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    item.level = level;
    SptestTF2Items_Write(handle, item);
}

static void SptestTF2Items_SetNumAttributes(Handle handle, int attributes)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    if (attributes < 0 || attributes > SPTEST_TF2ITEMS_MAX_ATTRIBUTES)
    {
        ThrowError("TF2Items: %d attributes is out of range (0-%d)", attributes, SPTEST_TF2ITEMS_MAX_ATTRIBUTES);
    }
    item.numAttributes = attributes;
    SptestTF2Items_Write(handle, item);
}

static void SptestTF2Items_SetAttribute(Handle handle, int slot, int attribute, float value)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    item.attributeIds[SptestTF2Items_Slot(slot)] = attribute;
    item.attributeValues[slot]                   = value;
    SptestTF2Items_Write(handle, item);
}

static int SptestTF2Items_GetFlags(Handle handle)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.flags;
}

static int SptestTF2Items_GetClassname(Handle handle, char[] dest, int size)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return strcopy(dest, size, item.classname);
}

static int SptestTF2Items_GetItemIndex(Handle handle)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.itemIndex;
}

static int SptestTF2Items_GetQuality(Handle handle)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.quality;
}

static int SptestTF2Items_GetLevel(Handle handle)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.level;
}

static int SptestTF2Items_GetNumAttributes(Handle handle)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.numAttributes;
}

static int SptestTF2Items_GetAttributeId(Handle handle, int slot)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.attributeIds[SptestTF2Items_Slot(slot)];
}

static float SptestTF2Items_GetAttributeValue(Handle handle, int slot)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    return item.attributeValues[SptestTF2Items_Slot(slot)];
}

static int SptestTF2Items_GiveNamedItem(int client, Handle handle)
{
    SptestTF2Item item;
    SptestTF2Items_Read(handle, item);
    if (client < 1 || client > MaxClients || !IsClientInGame(client))
    {
        ThrowError("TF2Items: client %d is not in game", client);
    }
    if (item.classname[0] == '\0')
    {
        ThrowError("TF2Items: the item has no classname (call TF2Items_SetClassname)");
    }
    int entity = CreateEntityByName(item.classname);
    if (entity == -1)
    {
        return -1;
    }
    SetEntProp(entity, Prop_Send, "m_iItemDefinitionIndex", item.itemIndex);
    SetEntProp(entity, Prop_Send, "m_iEntityQuality", item.quality);
    SetEntProp(entity, Prop_Send, "m_iEntityLevel", item.level);
    SetEntPropEnt(entity, Prop_Send, "m_hOwnerEntity", client);
    DispatchSpawn(entity);

    SptestTF2GivenAttribute given;
    given.entity = entity;
    for (int i = 0; i < item.numAttributes; i++)
    {
        given.attribute = item.attributeIds[i];
        given.value     = item.attributeValues[i];
        g_SptestTF2ItemsGiven.PushArray(given);
    }
    return entity;
}

public void __sptest_setup_tf2items()
{
    g_SptestTF2ItemsGiven = new ArrayList(sizeof(SptestTF2GivenAttribute));
    SPTest_AddLibrary("TF2Items");

    SPTest_MockNativeIfUsed("TF2Items_CreateItem", SptestTF2Items_CreateItem);
    SPTest_MockNativeIfUsed("TF2Items_SetFlags", SptestTF2Items_SetFlags);
    SPTest_MockNativeIfUsed("TF2Items_SetClassname", SptestTF2Items_SetClassname);
    SPTest_MockNativeIfUsed("TF2Items_SetItemIndex", SptestTF2Items_SetItemIndex);
    SPTest_MockNativeIfUsed("TF2Items_SetQuality", SptestTF2Items_SetQuality);
    SPTest_MockNativeIfUsed("TF2Items_SetLevel", SptestTF2Items_SetLevel);
    SPTest_MockNativeIfUsed("TF2Items_SetNumAttributes", SptestTF2Items_SetNumAttributes);
    SPTest_MockNativeIfUsed("TF2Items_SetAttribute", SptestTF2Items_SetAttribute);
    SPTest_MockNativeIfUsed("TF2Items_GetFlags", SptestTF2Items_GetFlags);
    SPTest_MockNativeIfUsed("TF2Items_GetClassname", SptestTF2Items_GetClassname);
    SPTest_MockNativeIfUsed("TF2Items_GetItemIndex", SptestTF2Items_GetItemIndex);
    SPTest_MockNativeIfUsed("TF2Items_GetQuality", SptestTF2Items_GetQuality);
    SPTest_MockNativeIfUsed("TF2Items_GetLevel", SptestTF2Items_GetLevel);
    SPTest_MockNativeIfUsed("TF2Items_GetNumAttributes", SptestTF2Items_GetNumAttributes);
    SPTest_MockNativeIfUsed("TF2Items_GetAttributeId", SptestTF2Items_GetAttributeId);
    SPTest_MockNativeIfUsed("TF2Items_GetAttributeValue", SptestTF2Items_GetAttributeValue);
    SPTest_MockNativeIfUsed("TF2Items_GiveNamedItem", SptestTF2Items_GiveNamedItem);
}
