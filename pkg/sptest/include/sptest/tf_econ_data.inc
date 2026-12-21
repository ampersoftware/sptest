/**
 * sptest fake of the TF Econ Data plugin (tf_econ_data.inc).
 *
 * Include it in a test file after the plugin. The real tf_econ_data.inc must
 * be on the include path (through "includes" in sptest.json), since the
 * plugin compiles against it:
 *
 *     #include "myplugin.sp"
 *     #include <sptest>
 *     #include <sptest/tf_econ_data>
 *
 * The item schema holds what the test defines with TF2EconFake_DefineItem,
 * and the "tf_econ_data" library exists. TF2Econ_TranslateWeaponEntForClass
 * knows the game's multi-class weapons. Natives that need more of the schema
 * than items (attributes, qualities, rarities, particles, addresses) are not
 * faked: a plugin that calls one fails naming it, and the test can SPTest_MockNative
 * it.
 */

#if defined _sptest_tf_econ_data_included
    #endinput
#endif
#define _sptest_tf_econ_data_included

#include <sptest>
#include <tf_econ_data>

enum struct SptestTF2EconItem
{
    int  itemdef;
    char classname[64];
    char name[128];
    int  loadoutSlot;
    int  quality;
    int  minLevel;
    int  maxLevel;
}

/** The items the test defined. */
static ArrayList g_SptestTF2EconItems;

/* ---------------------------------------------------------- for tests -- */

/**
 * Adds an item to the fake schema. loadoutSlot is the item's loadout slot
 * for every class (TF2Econ_GetItemLoadoutSlot), not its weapon slot: call
 * SPTest_DefineItem for the slot EquipPlayerWeapon puts it in.
 */
stock void       TF2EconFake_DefineItem(int itemdef, const char[] classname, int loadoutSlot = -1,
                                        const char[] name = "", int quality = 0, int minLevel = 1, int maxLevel = 1)
{
    SptestTF2EconItem item;
    item.itemdef = itemdef;
    strcopy(item.classname, sizeof(item.classname), classname);
    strcopy(item.name, sizeof(item.name), name);
    item.loadoutSlot = loadoutSlot;
    item.quality     = quality;
    item.minLevel    = minLevel;
    item.maxLevel    = maxLevel;
    g_SptestTF2EconItems.PushArray(item);
}

/* ---------------------------------------------------------- internals -- */

/** Copies the defined item into item and returns whether there is one. */
static bool SptestTF2Econ_Item(int itemdef, SptestTF2EconItem item)
{
    for (int i = 0; i < g_SptestTF2EconItems.Length; i++)
    {
        g_SptestTF2EconItems.GetArray(i, item);
        if (item.itemdef == itemdef)
        {
            return true;
        }
    }
    return false;
}

static bool SptestTF2Econ_IsValidItemDefinition(int itemdef)
{
    SptestTF2EconItem item;
    return SptestTF2Econ_Item(itemdef, item);
}

static bool SptestTF2Econ_GetItemName(int itemdef, char[] name, int maxlen)
{
    SptestTF2EconItem item;
    if (!SptestTF2Econ_Item(itemdef, item))
    {
        return false;
    }
    strcopy(name, maxlen, item.name);
    return true;
}

static bool SptestTF2Econ_GetItemClassName(int itemdef, char[] buffer, int maxlen)
{
    SptestTF2EconItem item;
    if (!SptestTF2Econ_Item(itemdef, item))
    {
        return false;
    }
    strcopy(buffer, maxlen, item.classname);
    return true;
}

static int SptestTF2Econ_GetItemLoadoutSlot(int itemdef, TFClassType playerClass)
{
    SptestTF2EconItem item;
    if (!SptestTF2Econ_Item(itemdef, item))
    {
        return -1;
    }
    return item.loadoutSlot;
}

static int SptestTF2Econ_GetItemDefaultLoadoutSlot(int itemdef)
{
    return SptestTF2Econ_GetItemLoadoutSlot(itemdef, TFClass_Unknown);
}

static bool SptestTF2Econ_GetItemLevelRange(int itemdef, int &iMinLevel, int &iMaxLevel)
{
    SptestTF2EconItem item;
    if (!SptestTF2Econ_Item(itemdef, item))
    {
        return false;
    }
    iMinLevel = item.minLevel;
    iMaxLevel = item.maxLevel;
    return true;
}

static int SptestTF2Econ_GetItemQuality(int itemdef)
{
    SptestTF2EconItem item;
    if (!SptestTF2Econ_Item(itemdef, item))
    {
        return 0;
    }
    return item.quality;
}

/**
 * The game's TranslateWeaponEntForClass: the classname a multi-class weapon
 * takes for each class, indexed by TFClassType. "" leaves it as it is.
 */
static bool SptestTF2Econ_TranslateWeaponEntForClass(char[] className, int maxlen, TFClassType playerClass)
{
    static const char weapons[][] = {
        "tf_weapon_shotgun", "tf_weapon_pistol", "tf_weapon_shovel", "tf_weapon_bottle",
        "saxxy", "tf_weapon_parachute"
    };
    static const char translations[][][] = {
  // unknown, scout, sniper, soldier, demoman, medic, heavy, pyro, spy, engineer
        {"",  "",                       "",               "tf_weapon_shotgun_soldier",     "",                            "",                  "tf_weapon_shotgun_hwg", "tf_weapon_shotgun_pyro", "",                "tf_weapon_shotgun_primary"},
        { "", "tf_weapon_pistol_scout", "",               "",                              "",                            "",                  "",                      "",                       "",                "tf_weapon_pistol"         },
        { "", "",                       "",               "tf_weapon_shovel",              "tf_weapon_bottle",            "",                  "",                      "",                       "",                ""                         },
        { "", "",                       "",               "tf_weapon_shovel",              "tf_weapon_bottle",            "",                  "",                      "",                       "",                ""                         },
        { "", "tf_weapon_bat",          "tf_weapon_club", "tf_weapon_shovel",              "tf_weapon_bottle",            "tf_weapon_bonesaw", "tf_weapon_fireaxe",     "tf_weapon_fireaxe",      "tf_weapon_knife", "tf_weapon_wrench"         },
        { "", "",                       "",               "tf_weapon_parachute_secondary", "tf_weapon_parachute_primary", "",                  "",                      "",                       "",                ""                         }
    };
    int class = view_as<int>(playerClass);
    if (class < 0 || class > 9)
    {
        return false;
    }
    for (int i = 0; i < sizeof(weapons); i++)
    {
        if (strcmp(className, weapons[i], false) == 0)
        {
            if (translations[i][class][0] == '\0')
            {
                return false;
            }
            strcopy(className, maxlen, translations[i][class]);
            return true;
        }
    }
    return false;
}

public void __sptest_setup_tf_econ_data()
{
    g_SptestTF2EconItems = new ArrayList(sizeof(SptestTF2EconItem));
    SPTest_AddLibrary("tf_econ_data");

    SPTest_MockNativeIfUsed("TF2Econ_IsValidItemDefinition", SptestTF2Econ_IsValidItemDefinition);
    SPTest_MockNativeIfUsed("TF2Econ_IsValidDefinitionIndex", SptestTF2Econ_IsValidItemDefinition);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemName", SptestTF2Econ_GetItemName);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemClassName", SptestTF2Econ_GetItemClassName);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemLoadoutSlot", SptestTF2Econ_GetItemLoadoutSlot);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemSlot", SptestTF2Econ_GetItemLoadoutSlot);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemDefaultLoadoutSlot", SptestTF2Econ_GetItemDefaultLoadoutSlot);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemLevelRange", SptestTF2Econ_GetItemLevelRange);
    SPTest_MockNativeIfUsed("TF2Econ_GetItemQuality", SptestTF2Econ_GetItemQuality);
    SPTest_MockNativeIfUsed("TF2Econ_TranslateWeaponEntForClass", SptestTF2Econ_TranslateWeaponEntForClass);
}
