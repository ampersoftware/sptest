/**
 * sptest fake of the TF2 Attributes plugin (tf2attributes.inc).
 *
 * Include it in a test file after the plugin. The real tf2attributes.inc must
 * be on the include path (through "includes" in sptest.json), since the
 * plugin compiles against it:
 *
 *     #include "myplugin.sp"
 *     #include <sptest>
 *     #include <sptest/tf2attributes>
 *
 * Attributes are stored per entity, and the "tf2attributes" library exists.
 * Attributes set by name and by definition index are the same attribute only
 * once the test links the two with TF2AttribFake_DefineAttribute. Natives
 * that depend on the game's attribute classes or schema (TF2Attrib_HookValue*,
 * TF2Attrib_GetStaticAttribs, TF2Attrib_GetSOCAttribs, ...) are not faked:
 * a plugin that calls one fails naming it, and the test can SPTest_MockNative it.
 */

#if defined _sptest_tf2attributes_included
    #endinput
#endif
#define _sptest_tf2attributes_included

#include <sptest>
#include <tf2attributes>

enum struct SptestTF2Attribute
{
    int   entity;   /**< -1 once removed */
    int   defIndex; /**< -1 when set by a name the test has not defined */
    char  name[128];
    float value;
}

enum struct SptestTF2AttributeName
{
    int  defIndex;
    char name[128];
}

/** Every attribute set, by address - 1; removed ones stay with entity -1. */
static ArrayList g_SptestTF2Attributes;
/** Attribute names the test linked to definition indexes. */
static ArrayList g_SptestTF2AttributeNames;

/* ---------------------------------------------------------- for tests -- */

/**
 * Links an attribute name to its definition index, so setting it one way and
 * reading it the other finds the same attribute. Once any name is defined,
 * TF2Attrib_IsValidAttributeName accepts only defined names.
 */
stock void       TF2AttribFake_DefineAttribute(int defIndex, const char[] name)
{
    SptestTF2AttributeName definition;
    definition.defIndex = defIndex;
    strcopy(definition.name, sizeof(definition.name), name);
    g_SptestTF2AttributeNames.PushArray(definition);
}

/**
 * Returns whether the entity has the attribute, by name.
 */
stock bool TF2AttribFake_Has(int entity, const char[] name)
{
    return SptestTF2Attrib_Find(entity, SptestTF2Attrib_IndexOf(name), name) != -1;
}

/**
 * Returns the value of the entity's attribute, by name, or fallback when it
 * is not set.
 */
stock float TF2AttribFake_Get(int entity, const char[] name, float fallback = 0.0)
{
    int found = SptestTF2Attrib_Find(entity, SptestTF2Attrib_IndexOf(name), name);
    if (found == -1)
    {
        return fallback;
    }
    SptestTF2Attribute attribute;
    g_SptestTF2Attributes.GetArray(found, attribute);
    return attribute.value;
}

/* ---------------------------------------------------------- internals -- */

/** Returns the definition index the test gave name, or -1. */
static int SptestTF2Attrib_IndexOf(const char[] name)
{
    SptestTF2AttributeName definition;
    for (int i = 0; i < g_SptestTF2AttributeNames.Length; i++)
    {
        g_SptestTF2AttributeNames.GetArray(i, definition);
        if (strcmp(definition.name, name, false) == 0)
        {
            return definition.defIndex;
        }
    }
    return -1;
}

/** Copies the name the test gave defIndex into name, or "" without one. */
static void SptestTF2Attrib_NameOf(int defIndex, char[] name, int maxlen)
{
    name[0] = '\0';
    SptestTF2AttributeName definition;
    for (int i = 0; i < g_SptestTF2AttributeNames.Length; i++)
    {
        g_SptestTF2AttributeNames.GetArray(i, definition);
        if (definition.defIndex == defIndex)
        {
            strcopy(name, maxlen, definition.name);
            return;
        }
    }
}

/** Returns the slot of the entity's attribute with defIndex or name, or -1. */
static int SptestTF2Attrib_Find(int entity, int defIndex, const char[] name)
{
    SptestTF2Attribute attribute;
    for (int i = 0; i < g_SptestTF2Attributes.Length; i++)
    {
        g_SptestTF2Attributes.GetArray(i, attribute);
        if (attribute.entity != entity)
        {
            continue;
        }
        if ((defIndex != -1 && attribute.defIndex == defIndex)
            || (name[0] != '\0' && strcmp(attribute.name, name, false) == 0))
        {
            return i;
        }
    }
    return -1;
}

static bool SptestTF2Attrib_Set(int entity, int defIndex, const char[] name, float value)
{
    if (!IsValidEntity(entity))
    {
        ThrowError("TF2Attrib: invalid entity %d", entity);
    }
    SptestTF2Attribute attribute;
    int                found = SptestTF2Attrib_Find(entity, defIndex, name);
    if (found != -1)
    {
        g_SptestTF2Attributes.GetArray(found, attribute);
        attribute.value = value;
        g_SptestTF2Attributes.SetArray(found, attribute);
        return true;
    }
    attribute.entity   = entity;
    attribute.defIndex = defIndex;
    strcopy(attribute.name, sizeof(attribute.name), name);
    attribute.value = value;
    g_SptestTF2Attributes.PushArray(attribute);
    return true;
}

static bool SptestTF2Attrib_Remove(int entity, int defIndex, const char[] name)
{
    int found = SptestTF2Attrib_Find(entity, defIndex, name);
    if (found == -1)
    {
        return false;
    }
    g_SptestTF2Attributes.Set(found, -1, SptestTF2Attribute::entity);
    return true;
}

/** Returns the slot an attribute address points at, raising an error for a bad one. */
static int SptestTF2Attrib_Slot(Address pAttrib)
{
    int slot = view_as<int>(pAttrib) - 1;
    if (slot < 0 || slot >= g_SptestTF2Attributes.Length
        || g_SptestTF2Attributes.Get(slot, SptestTF2Attribute::entity) == -1)
    {
        ThrowError("TF2Attrib: invalid attribute address %x", pAttrib);
    }
    return slot;
}

static bool SptestTF2Attrib_SetByName(int iEntity, const char[] strAttrib, float flValue)
{
    return SptestTF2Attrib_Set(iEntity, SptestTF2Attrib_IndexOf(strAttrib), strAttrib, flValue);
}

static bool SptestTF2Attrib_SetByDefIndex(int iEntity, int iDefIndex, float flValue)
{
    char name[128];
    SptestTF2Attrib_NameOf(iDefIndex, name, sizeof(name));
    return SptestTF2Attrib_Set(iEntity, iDefIndex, name, flValue);
}

static bool SptestTF2Attrib_SetFromStringValue(int iEntity, const char[] strAttrib, const char[] strValue)
{
    return SptestTF2Attrib_Set(iEntity, SptestTF2Attrib_IndexOf(strAttrib), strAttrib, StringToFloat(strValue));
}

static Address SptestTF2Attrib_GetByName(int iEntity, const char[] strAttrib)
{
    return view_as<Address>(SptestTF2Attrib_Find(iEntity, SptestTF2Attrib_IndexOf(strAttrib), strAttrib) + 1);
}

static Address SptestTF2Attrib_GetByDefIndex(int iEntity, int iDefIndex)
{
    char name[128];
    SptestTF2Attrib_NameOf(iDefIndex, name, sizeof(name));
    return view_as<Address>(SptestTF2Attrib_Find(iEntity, iDefIndex, name) + 1);
}

static bool SptestTF2Attrib_RemoveByName(int iEntity, const char[] strAttrib)
{
    return SptestTF2Attrib_Remove(iEntity, SptestTF2Attrib_IndexOf(strAttrib), strAttrib);
}

static bool SptestTF2Attrib_RemoveByDefIndex(int iEntity, int iDefIndex)
{
    char name[128];
    SptestTF2Attrib_NameOf(iDefIndex, name, sizeof(name));
    return SptestTF2Attrib_Remove(iEntity, iDefIndex, name);
}

static bool SptestTF2Attrib_RemoveAll(int iEntity)
{
    for (int i = 0; i < g_SptestTF2Attributes.Length; i++)
    {
        if (g_SptestTF2Attributes.Get(i, SptestTF2Attribute::entity) == iEntity)
        {
            g_SptestTF2Attributes.Set(i, -1, SptestTF2Attribute::entity);
        }
    }
    return true;
}

static bool SptestTF2Attrib_ClearCache(int iEntity)
{
    return true;
}

static void SptestTF2Attrib_SetDefIndex(Address pAttrib, int iDefIndex)
{
    g_SptestTF2Attributes.Set(SptestTF2Attrib_Slot(pAttrib), iDefIndex, SptestTF2Attribute::defIndex);
}

static int SptestTF2Attrib_GetDefIndex(Address pAttrib)
{
    return g_SptestTF2Attributes.Get(SptestTF2Attrib_Slot(pAttrib), SptestTF2Attribute::defIndex);
}

static void SptestTF2Attrib_SetValue(Address pAttrib, float flValue)
{
    g_SptestTF2Attributes.Set(SptestTF2Attrib_Slot(pAttrib), flValue, SptestTF2Attribute::value);
}

static float SptestTF2Attrib_GetValue(Address pAttrib)
{
    return g_SptestTF2Attributes.Get(SptestTF2Attrib_Slot(pAttrib), SptestTF2Attribute::value);
}

static int SptestTF2Attrib_ListDefIndices(int iEntity, int[] iDefIndices, int iMaxLen)
{
    int                count;
    SptestTF2Attribute attribute;
    for (int i = 0; i < g_SptestTF2Attributes.Length && count < iMaxLen; i++)
    {
        g_SptestTF2Attributes.GetArray(i, attribute);
        if (attribute.entity == iEntity && attribute.defIndex != -1)
        {
            iDefIndices[count++] = attribute.defIndex;
        }
    }
    return count;
}

static bool SptestTF2Attrib_IsValidAttributeName(const char[] strAttrib)
{
    return g_SptestTF2AttributeNames.Length == 0 || SptestTF2Attrib_IndexOf(strAttrib) != -1;
}

static void SptestTF2Attrib_AddCustomPlayerAttribute(int client, const char[] strAttrib, float flValue, float flDuration)
{
    SptestTF2Attrib_Set(client, SptestTF2Attrib_IndexOf(strAttrib), strAttrib, flValue);
}

static void SptestTF2Attrib_RemoveCustomPlayerAttribute(int client, const char[] strAttrib)
{
    SptestTF2Attrib_Remove(client, SptestTF2Attrib_IndexOf(strAttrib), strAttrib);
}

static bool SptestTF2Attrib_IsReady()
{
    return true;
}

public void __sptest_setup_tf2attributes()
{
    g_SptestTF2Attributes     = new ArrayList(sizeof(SptestTF2Attribute));
    g_SptestTF2AttributeNames = new ArrayList(sizeof(SptestTF2AttributeName));
    SPTest_AddLibrary("tf2attributes");

    SPTest_MockNativeIfUsed("TF2Attrib_SetByName", SptestTF2Attrib_SetByName);
    SPTest_MockNativeIfUsed("TF2Attrib_SetByDefIndex", SptestTF2Attrib_SetByDefIndex);
    SPTest_MockNativeIfUsed("TF2Attrib_SetFromStringValue", SptestTF2Attrib_SetFromStringValue);
    SPTest_MockNativeIfUsed("TF2Attrib_GetByName", SptestTF2Attrib_GetByName);
    SPTest_MockNativeIfUsed("TF2Attrib_GetByDefIndex", SptestTF2Attrib_GetByDefIndex);
    SPTest_MockNativeIfUsed("TF2Attrib_RemoveByName", SptestTF2Attrib_RemoveByName);
    SPTest_MockNativeIfUsed("TF2Attrib_RemoveByDefIndex", SptestTF2Attrib_RemoveByDefIndex);
    SPTest_MockNativeIfUsed("TF2Attrib_RemoveAll", SptestTF2Attrib_RemoveAll);
    SPTest_MockNativeIfUsed("TF2Attrib_ClearCache", SptestTF2Attrib_ClearCache);
    SPTest_MockNativeIfUsed("TF2Attrib_SetDefIndex", SptestTF2Attrib_SetDefIndex);
    SPTest_MockNativeIfUsed("TF2Attrib_GetDefIndex", SptestTF2Attrib_GetDefIndex);
    SPTest_MockNativeIfUsed("TF2Attrib_SetValue", SptestTF2Attrib_SetValue);
    SPTest_MockNativeIfUsed("TF2Attrib_GetValue", SptestTF2Attrib_GetValue);
    SPTest_MockNativeIfUsed("TF2Attrib_ListDefIndices", SptestTF2Attrib_ListDefIndices);
    SPTest_MockNativeIfUsed("TF2Attrib_IsValidAttributeName", SptestTF2Attrib_IsValidAttributeName);
    SPTest_MockNativeIfUsed("TF2Attrib_AddCustomPlayerAttribute", SptestTF2Attrib_AddCustomPlayerAttribute);
    SPTest_MockNativeIfUsed("TF2Attrib_RemoveCustomPlayerAttribute", SptestTF2Attrib_RemoveCustomPlayerAttribute);
    SPTest_MockNativeIfUsed("TF2Attrib_IsReady", SptestTF2Attrib_IsReady);
}
