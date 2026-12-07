// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).diagnosticSnapshot
// address: 0x71f860
// body: available
// range: 0x71f860-0x721078 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00720fb9) */
/* WARNING: Removing unreachable block (ram,0x00720f12) */
/* WARNING: Removing unreachable block (ram,0x00720e47) */
/* WARNING: Removing unreachable block (ram,0x00720cee) */
/* WARNING: Removing unreachable block (ram,0x00720bff) */
/* WARNING: Removing unreachable block (ram,0x00720b32) */
/* WARNING: Removing unreachable block (ram,0x007209d9) */
/* WARNING: Removing unreachable block (ram,0x007208e5) */
/* WARNING: Removing unreachable block (ram,0x007207d9) */
/* WARNING: Removing unreachable block (ram,0x00720677) */
/* WARNING: Removing unreachable block (ram,0x0072058c) */
/* WARNING: Removing unreachable block (ram,0x007204b1) */
/* WARNING: Removing unreachable block (ram,0x0072038f) */
/* WARNING: Removing unreachable block (ram,0x0072026c) */
/* WARNING: Removing unreachable block (ram,0x007201e5) */
/* WARNING: Removing unreachable block (ram,0x0071fb8d) */
/* WARNING: Removing unreachable block (ram,0x0071fdfc) */
/* WARNING: Removing unreachable block (ram,0x0071fbf8) */
/* WARNING: Removing unreachable block (ram,0x00720006) */
/* WARNING: Removing unreachable block (ram,0x007202e2) */
/* WARNING: Removing unreachable block (ram,0x0072043c) */
/* WARNING: Removing unreachable block (ram,0x0072050c) */
/* WARNING: Removing unreachable block (ram,0x00720602) */
/* WARNING: Removing unreachable block (ram,0x0072072c) */
/* WARNING: Removing unreachable block (ram,0x0072088c) */
/* WARNING: Removing unreachable block (ram,0x00720967) */
/* WARNING: Removing unreachable block (ram,0x00720a87) */
/* WARNING: Removing unreachable block (ram,0x00720ba7) */
/* WARNING: Removing unreachable block (ram,0x00720c79) */
/* WARNING: Removing unreachable block (ram,0x00720d98) */
/* WARNING: Removing unreachable block (ram,0x00720eb9) */
/* WARNING: Removing unreachable block (ram,0x00720f64) */
/* WARNING: Removing unreachable block (ram,0x0072102c) */
/* WARNING: Removing unreachable block (ram,0x0071fe42) */
/* WARNING: Removing unreachable block (ram,0x0071fc6d) */
/* WARNING: Removing unreachable block (ram,0x0071fcca) */
/* WARNING: Removing unreachable block (ram,0x0071fe86) */
/* WARNING: Removing unreachable block (ram,0x00720132) */
/* WARNING: Removing unreachable block (ram,0x0072006e) */
/* WARNING: Removing unreachable block (ram,0x0072018c) */
/* Golang function info: {@address 00a651d8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/telemetry.go:202
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).diagnosticSnapshot(8) ???
   Golang signature [params_missing, return_info_missing]: func (*Stats) diagnosticSnapshot(???) ???
   Golang method in type {@address 008006c0 *tunnel.Stats} */

undefined8
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__diagnosticSnapshot
          (pxcloud_next_internal_tunnel_Stats *self)

{
  sdword *psVar1;
  uint *puVar2;
  uint uVar3;
  code *pcVar4;
  internal_runtime_maps_Map *piVar5;
  uint uVar6;
  unsafe_Pointer pvVar7;
  undefined8 *puVar8;
  undefined8 uVar9;
  undefined8 *puVar10;
  uint64 uVar11;
  int iVar12;
  unsafe_Pointer pvVar13;
  undefined8 uVar14;
  int iVar15;
  int iVar16;
  undefined1 *puVar17;
  undefined1 *unaff_RBP;
  undefined1 *puVar18;
  string *psVar19;
  sdword sVar20;
  uint uVar21;
  string sVar22;
  string s;
  string s_00;
  string s_01;
  string s_02;
  string s_03;
  string s_04;
  string s_05;
  string s_06;
  string s_07;
  string s_08;
  string s_09;
  string s_10;
  string s_11;
  string s_12;
  string s_13;
  string s_14;
  string s_15;
  string s_16;
  string s_17;
  string s_18;
  string s_19;
  string s_20;
  string s_21;
  string s_22;
  string s_23;
  string s_24;
  string s_25;
  string s_26;
  string s_27;
  string s_28;
  string s_29;
  string s_30;
  string s_31;
  string s_32;
  string s_33;
  string s_34;
  string s_35;
  string s_36;
  string s_37;
  string s_38;
  pxcloud_next_internal_tunnel_Stats *self_spill;
  
  pvVar13 = (unsafe_Pointer)0x0;
  uVar14 = 0;
  do {
    puVar17 = (undefined1 *)register0x00000020;
    puVar18 = unaff_RBP;
    if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0x3c8)) {
      puVar18 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + 0xf0) = self;
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71f89a;
      piVar5 = runtime::runtime_makemap
                         (&map_string_uint64___Map_type,0x14,(internal_runtime_maps_Map *)0x0);
      puVar17 = (undefined1 *)((int)register0x00000020 + -0x448);
      *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x398) = piVar5;
      puVar8 = (undefined8 *)((int)register0x00000020 + -0x2e0);
      psVar19 = &gostr_input_unavailable;
      sVar20 = 5;
      do {
        iVar15 = psVar19->len;
        *puVar8 = psVar19->str;
        puVar8[1] = iVar15;
        iVar15 = psVar19[1].len;
        puVar8[2] = psVar19[1].str;
        puVar8[3] = iVar15;
        iVar15 = psVar19[2].len;
        puVar8[4] = psVar19[2].str;
        puVar8[5] = iVar15;
        iVar15 = psVar19[3].len;
        puVar8[6] = psVar19[3].str;
        puVar8[7] = iVar15;
        psVar19 = psVar19 + 4;
        puVar8 = puVar8 + 8;
        sVar20 = sVar20 + -1;
      } while (sVar20 != 0);
      psVar19 = (string *)((int)register0x00000020 + -0x2e0);
      iVar15 = 0;
      while (iVar15 < 0x14) {
        *(int *)((int)register0x00000020 + -0x3f0) = iVar15;
        *(string **)((int)register0x00000020 + -0x168) = psVar19;
        sVar22 = *psVar19;
        *(undefined8 *)((int)register0x00000020 + -0x410) =
             *(undefined8 *)(*(int *)((int)register0x00000020 + 0xf0) + iVar15 * 8);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71f92e;
        puVar8 = runtime::runtime_mapassign_faststr(&map_string_uint64___Map_type,piVar5,sVar22);
        *puVar8 = *(undefined8 *)((int)register0x00000020 + -0x410);
        psVar19 = (string *)(*(int *)((int)register0x00000020 + -0x168) + 0x10);
        piVar5 = *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x398);
        iVar15 = *(int *)((int)register0x00000020 + -0x3f0) + 1;
      }
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71f96b;
      piVar5 = runtime::runtime_makemap
                         (&map_string_interface______Map_type,0xb,(internal_runtime_maps_Map *)0x0);
      *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3b8) = piVar5;
      iVar15 = *(int *)((int)register0x00000020 + 0xf0);
      LOCK();
      psVar1 = (sdword *)(iVar15 + 0x108);
      sVar20 = *psVar1;
      *psVar1 = *psVar1 + 1;
      UNLOCK();
      if ((sdword)(sVar20 + 1) < 0) {
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71f99f;
        sync::sync_runtime_SemacquireRWMutexR((uint32 *)(iVar15 + 0x104),false,0);
        iVar15 = *(int *)((int)register0x00000020 + 0xf0);
      }
      puVar8 = (undefined8 *)((int)register0x00000020 + -0x390);
      *puVar8 = gostr_input.str;
      *(int *)((int)register0x00000020 + -0x388) = gostr_input.len;
      *(char **)((int)register0x00000020 + -0x380) = gostr_direct.str;
      *(int *)((int)register0x00000020 + -0x378) = gostr_direct.len;
      *(char **)((int)register0x00000020 + -0x370) = gostr_reliable.str;
      *(int *)((int)register0x00000020 + -0x368) = gostr_reliable.len;
      *(char **)((int)register0x00000020 + -0x360) = gostr_control.str;
      *(int *)((int)register0x00000020 + -0x358) = gostr_control.len;
      *(char **)((int)register0x00000020 + -0x350) = gostr_receive.str;
      *(int *)((int)register0x00000020 + -0x348) = gostr_receive.len;
      *(char **)((int)register0x00000020 + -0x340) = gostr_wire.str;
      *(int *)((int)register0x00000020 + -0x338) = gostr_wire.len;
      *(char **)((int)register0x00000020 + -0x330) = gostr_kcp_receive.str;
      *(int *)((int)register0x00000020 + -0x328) = gostr_kcp_receive.len;
      *(char **)((int)register0x00000020 + -800) = gostr_bulk.str;
      *(int *)((int)register0x00000020 + -0x318) = gostr_bulk.len;
      *(char **)((int)register0x00000020 + -0x310) = gostr_receive_direct.str;
      *(int *)((int)register0x00000020 + -0x308) = gostr_receive_direct.len;
      *(char **)((int)register0x00000020 + -0x300) = gostr_receive_bulk.str;
      *(int *)((int)register0x00000020 + -0x2f8) = gostr_receive_bulk.len;
      *(char **)((int)register0x00000020 + -0x2f0) = gostr_input_direct.str;
      *(int *)((int)register0x00000020 + -0x2e8) = gostr_input_direct.len;
      iVar16 = 0;
      while (iVar16 < 0xb) {
        *(int *)((int)register0x00000020 + -0x3f8) = iVar16;
        *(undefined8 **)((int)register0x00000020 + -0x168) = puVar8;
        puVar10 = *(undefined8 **)(iVar15 + 0x110 + iVar16 * 0x10);
        *(undefined8 *)((int)register0x00000020 + -0x3a8) = *puVar8;
        *(undefined8 *)((int)register0x00000020 + -0x400) = puVar8[1];
        *(undefined8 *)((int)register0x00000020 + -0x3e0) =
             *(undefined8 *)(iVar15 + 0x118 + iVar16 * 0x10);
        if (puVar10 == (undefined8 *)0x0) {
          uVar6 = 0;
        }
        else {
          pcVar4 = (code *)*puVar10;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fac2;
          uVar6 = (*pcVar4)();
          iVar16 = *(int *)((int)register0x00000020 + -0x3f8);
          iVar15 = *(int *)((int)register0x00000020 + 0xf0);
        }
        *(uint *)((int)register0x00000020 + -1000) = uVar6;
        puVar2 = (uint *)(iVar15 + iVar16 * 8 + 0xa0);
        *(uint **)((int)register0x00000020 + -0x170) = puVar2;
        uVar21 = *puVar2;
        while (uVar21 < uVar6) {
          LOCK();
          uVar3 = *puVar2;
          if (uVar21 == uVar3) {
            *puVar2 = uVar6;
          }
          UNLOCK();
          if (uVar21 == uVar3) break;
          uVar21 = *puVar2;
        }
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fb36;
        piVar5 = runtime::runtime_makemap_small();
        *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180) = piVar5;
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fb48;
        pvVar7 = runtime::runtime_convT64(*(uint64 *)((int)register0x00000020 + -1000));
        *(unsafe_Pointer *)((int)register0x00000020 + -0x1a0) = pvVar7;
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fb70;
        sVar22.len = 7;
        sVar22.str = "packets";
        puVar8 = runtime::runtime_mapassign_faststr
                           (&map_string_interface______Map_type,
                            *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),sVar22
                           );
        *puVar8 = &int___Int_type;
        puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x1a0);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fbb3;
        pvVar7 = runtime::runtime_convT64(*(uint64 *)((int)register0x00000020 + -0x3e0));
        *(unsafe_Pointer *)((int)register0x00000020 + -0x1a0) = pvVar7;
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fbdb;
        s.len = 0x10;
        s.str = "capacity_packets";
        puVar8 = runtime::runtime_mapassign_faststr
                           (&map_string_interface______Map_type,
                            *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s);
        *puVar8 = &int___Int_type;
        puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x1a0);
        uVar11 = **(uint64 **)((int)register0x00000020 + -0x170);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fc28;
        pvVar7 = runtime::runtime_convT64(uVar11);
        *(unsafe_Pointer *)((int)register0x00000020 + -0x1a0) = pvVar7;
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fc50;
        s_00.len = 0x15;
        s_00.str = "observed_peak_packets";
        puVar8 = runtime::runtime_mapassign_faststr
                           (&map_string_interface______Map_type,
                            *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_00);
        *puVar8 = &uint64___Uint64_type;
        puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x1a0);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fcaa;
        s_01.len = *(int *)((int)register0x00000020 + -0x400);
        s_01.str = *(char **)((int)register0x00000020 + -0x3a8);
        puVar8 = runtime::runtime_mapassign_faststr
                           (&map_string_interface______Map_type,
                            *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3b8),s_01);
        *puVar8 = &map_string_interface______Map_type;
        puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x180);
        puVar8 = (undefined8 *)(*(int *)((int)register0x00000020 + -0x168) + 0x10);
        iVar15 = *(int *)((int)register0x00000020 + 0xf0);
        iVar16 = *(int *)((int)register0x00000020 + -0x3f8) + 1;
      }
      puVar8 = *(undefined8 **)(iVar15 + 0x1c0);
      LOCK();
      psVar1 = (sdword *)(iVar15 + 0x108);
      sVar20 = *psVar1;
      *psVar1 = *psVar1 + -1;
      UNLOCK();
      if ((sdword)(sVar20 + -1) < 0) {
        *(undefined8 **)((int)register0x00000020 + -0x3c0) = puVar8;
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fd18;
        sync::sync___RWMutex__rUnlockSlow((sync_RWMutex *)(iVar15 + 0xf8));
        puVar8 = *(undefined8 **)((int)register0x00000020 + -0x3c0);
      }
      if (puVar8 == (undefined8 *)0x0) {
        uVar9 = 0;
      }
      else {
        pcVar4 = (code *)*puVar8;
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fd3e;
        uVar9 = (*pcVar4)();
      }
      *(undefined8 *)((int)register0x00000020 + -0x3a0) = uVar9;
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fd4e;
      piVar5 = runtime::runtime_makemap_small();
      *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3c8) = piVar5;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x98) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x90) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x88) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x80) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x78) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x70) = uVar14;
      sVar20 = 3;
      puVar8 = (undefined8 *)((int)register0x00000020 + -0x160);
      do {
        puVar10 = puVar8;
        *puVar10 = pvVar13;
        puVar10[1] = uVar14;
        puVar10[2] = pvVar13;
        puVar10[3] = uVar14;
        puVar10[4] = pvVar13;
        puVar10[5] = uVar14;
        puVar10[6] = pvVar13;
        puVar10[7] = uVar14;
        sVar20 = sVar20 + -1;
        puVar8 = puVar10 + 8;
      } while (sVar20 != 0);
      puVar10[7] = pvVar13;
      puVar10[8] = uVar14;
      *(undefined8 *)((int)register0x00000020 + -0x160) = 0x8080808080808080;
      *(undefined1 **)((int)register0x00000020 + -0x88) =
           (undefined1 *)((int)register0x00000020 + -0x160);
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fdc5;
      uVar11 = runtime::runtime_rand();
      *(uint64 *)((int)register0x00000020 + -0x90) = uVar11;
      *(undefined1 *)((int)register0x00000020 + -0x421) = 1;
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fdeb;
      puVar8 = runtime::runtime_mapassign
                         (&map_uint8_string___Map_type,
                          (internal_runtime_maps_Map *)((int)register0x00000020 + -0x98),
                          (undefined1 *)((int)register0x00000020 + -0x421));
      puVar8[1] = 7;
      *puVar8 = &DAT_0081fe2b;
      *(undefined1 *)((int)register0x00000020 + -0x422) = 2;
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fe30;
      puVar8 = runtime::runtime_mapassign
                         (&map_uint8_string___Map_type,
                          (internal_runtime_maps_Map *)((int)register0x00000020 + -0x98),
                          (undefined1 *)((int)register0x00000020 + -0x422));
      puVar8[1] = 6;
      *puVar8 = "direct";
      *(undefined1 *)((int)register0x00000020 + -0x423) = 3;
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fe75;
      puVar8 = runtime::runtime_mapassign
                         (&map_uint8_string___Map_type,
                          (internal_runtime_maps_Map *)((int)register0x00000020 + -0x98),
                          (undefined1 *)((int)register0x00000020 + -0x423));
      puVar8[1] = 7;
      *puVar8 = "control";
      ((internal_runtime_maps_Iter *)((int)register0x00000020 + -0x68))->key = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x60) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x58) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x50) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x48) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x40) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x38) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x30) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x28) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x20) = uVar14;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x18) = pvVar13;
      *(undefined8 *)((int)register0x00000020 + -0x10) = uVar14;
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fed4;
      runtime::runtime_mapIterStart
                (&map_uint8_string___Map_type,
                 (internal_runtime_maps_Map *)((int)register0x00000020 + -0x98),
                 (internal_runtime_maps_Iter *)((int)register0x00000020 + -0x68));
      while( true ) {
        if (*(byte **)((int)register0x00000020 + -0x68) == (byte *)0x0) {
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720038;
          piVar5 = runtime::runtime_makemap
                             (&map_string_interface______Map_type,0xb,
                              (internal_runtime_maps_Map *)0x0);
          *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180) = piVar5;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72005b;
          s_05.len = 5;
          s_05.str = "scope";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,piVar5,s_05);
          *puVar8 = &string___String_type;
          puVar8[1] = &gostr_cumulative_process_counters__liv;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72008a;
          piVar5 = runtime::runtime_makemap_small();
          *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x188) = piVar5;
          *(int *)((int)register0x00000020 + -0x3e0) = (int)DAT_00b567a0;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7200b9;
          s_06.len = 7;
          s_06.str = "num_cpu";
          puVar8 = runtime::runtime_mapassign_faststr(&map_string_int___Map_type,piVar5,s_06);
          *puVar8 = *(undefined8 *)((int)register0x00000020 + -0x3e0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7200c8;
          iVar12 = runtime::runtime_GOMAXPROCS(0);
          *(int *)((int)register0x00000020 + -0x3e0) = iVar12;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7200ed;
          s_07.len = 10;
          s_07.str = "gomaxprocs";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_int___Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x188),s_07
                             );
          *puVar8 = *(undefined8 *)((int)register0x00000020 + -0x3e0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720115;
          s_08.len = 7;
          s_08.str = "runtime";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_08
                             );
          *puVar8 = &map_string_int___Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x188);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72016e;
          s_09.len = 0xd;
          s_09.str = "drop_by_stage";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_09
                             );
          *puVar8 = &map_string_uint64___Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x398);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7201c8;
          s_10.len = 6;
          s_10.str = "queues";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_10
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x3b8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720206;
          piVar5 = runtime::runtime_makemap_small();
          *(internal_runtime_maps_Map **)((int)register0x00000020 + -400) = piVar5;
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1c8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720225;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72024d;
          s_11.len = 5;
          s_11.str = "calls";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_11);
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1d0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72029c;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7202c5;
          s_12.len = 6;
          s_12.str = "errors";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_12);
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1d8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72034a;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720372;
          s_13.len = 0xd;
          s_13.str = "wall_total_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_13);
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1e0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7203f7;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72041f;
          s_14.len = 0xb;
          s_14.str = "wall_max_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_14);
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1e8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72046c;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720494;
          s_15.len = 0x12;
          s_15.str = "calls_at_least_1ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_15);
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7204ed;
          s_16.len = 0xe;
          s_16.str = "reliable_write";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_16
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -400);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72052d;
          piVar5 = runtime::runtime_makemap_small();
          *(internal_runtime_maps_Map **)((int)register0x00000020 + -400) = piVar5;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720545;
          pvVar13 = runtime::runtime_convT64(*(uint64 *)((int)register0x00000020 + 0xc0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72056d;
          s_17.len = 0xf;
          s_17.str = "configured_mbps";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_17);
          *puVar8 = &int___Int_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1f0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7205bc;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7205e5;
          s_18.len = 5;
          s_18.str = "waits";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_18);
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x210);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720632;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72065a;
          s_19.len = 0xf;
          s_19.str = "cancelled_waits";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_19);
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x1f8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7206e5;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72070d;
          s_20.len = 0x11;
          s_20.str = "requested_wait_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_20);
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x200);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720794;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7207bc;
          s_21.len = 0xe;
          s_21.str = "actual_wait_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_21);
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x208);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720845;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72086d;
          s_22.len = 0x14;
          s_22.str = "max_wait_lateness_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -400),s_22);
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7208c8;
          s_23.len = 5;
          s_23.str = "pacer";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_23
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -400);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720907;
          piVar5 = runtime::runtime_makemap_small();
          *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d0) = piVar5;
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 600);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720925;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72094a;
          s_24.len = 5;
          s_24.str = "calls";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d0),s_24
                             );
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x260);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720997;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x7209bc;
          s_25.len = 6;
          s_25.str = "errors";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d0),s_25
                             );
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x268);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720a45;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720a6a;
          s_26.len = 0xd;
          s_26.str = "wall_total_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d0),s_26
                             );
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x270);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720af0;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720b15;
          s_27.len = 0xb;
          s_27.str = "wall_max_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d0),s_27
                             );
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x278);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720b65;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720b8a;
          s_28.len = 0x12;
          s_28.str = "calls_at_least_1ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d0),s_28
                             );
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720be5;
          s_29.len = 0x17;
          s_29.str = "dtls_set_write_deadline";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_29
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x3d0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720c1e;
          piVar5 = runtime::runtime_makemap_small();
          *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d8) = piVar5;
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x280);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720c37;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720c5c;
          s_30.len = 5;
          s_30.str = "calls";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d8),s_30
                             );
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x288);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720cac;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720cd1;
          s_31.len = 6;
          s_31.str = "errors";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d8),s_31
                             );
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x290);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720d56;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720d7b;
          s_32.len = 0xd;
          s_32.str = "wall_total_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d8),s_32
                             );
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar6 = *(uint *)(*(int *)((int)register0x00000020 + 0xf0) + 0x298);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720e05;
          pvVar13 = runtime::runtime_convT64((uint64)((double)uVar6 / 1000000.0));
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720e2a;
          s_33.len = 0xb;
          s_33.str = "wall_max_ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d8),s_33
                             );
          *puVar8 = &float64___Float64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          uVar11 = *(uint64 *)(*(int *)((int)register0x00000020 + 0xf0) + 0x2a0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720e77;
          pvVar13 = runtime::runtime_convT64(uVar11);
          *(unsafe_Pointer *)((int)register0x00000020 + -0x168) = pvVar13;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720e9c;
          s_34.len = 0x12;
          s_34.str = "calls_at_least_1ms";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3d8),s_34
                             );
          *puVar8 = &uint64___Uint64_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x168);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720ef8;
          s_35.len = 10;
          s_35.str = "dtls_write";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_35
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x3d8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720f47;
          s_36.len = 0xb;
          s_36.str = "kcp_session";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_36
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x3a0);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720f9c;
          s_37.len = 4;
          s_37.str = "wire";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_37
                             );
          *puVar8 = &map_string_interface______Map_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x3c8);
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x720fe5;
          uVar14 = github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___Snmp__Copy(DAT_00b33fc8)
          ;
          *(undefined8 *)((int)register0x00000020 + -0x198) = uVar14;
          *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72100d;
          s_38.len = 0xb;
          s_38.str = "kcp_process";
          puVar8 = runtime::runtime_mapassign_faststr
                             (&map_string_interface______Map_type,
                              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x180),s_38
                             );
          *puVar8 = &github.com/xtaci/kcp-go/v5::_kcp_Snmp___Pointer_type;
          puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x198);
          return *(undefined8 *)((int)register0x00000020 + -0x180);
        }
        *(uint *)((int)register0x00000020 + -0x3e0) =
             (uint)**(byte **)((int)register0x00000020 + -0x68);
        *(undefined8 *)((int)register0x00000020 + -0x3b0) =
             **(undefined8 **)((int)register0x00000020 + -0x60);
        *(undefined8 *)((int)register0x00000020 + -0x408) =
             (*(undefined8 **)((int)register0x00000020 + -0x60))[1];
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71ff25;
        piVar5 = runtime::runtime_makemap_small();
        uVar6 = *(uint *)((int)register0x00000020 + -0x3e0);
        if (3 < uVar6) break;
        *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x178) = piVar5;
        *(uint *)((int)register0x00000020 + -0x170) =
             *(int *)((int)register0x00000020 + 0xf0) + uVar6 * 8 + 0x238;
        *(undefined8 *)((int)register0x00000020 + -0x418) =
             *(undefined8 *)(*(int *)((int)register0x00000020 + 0xf0) + uVar6 * 8 + 0x218);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71ff85;
        s_02.len = 0xf;
        s_02.str = "accepted_frames";
        puVar8 = runtime::runtime_mapassign_faststr(&map_string_uint64___Map_type,piVar5,s_02);
        *puVar8 = *(undefined8 *)((int)register0x00000020 + -0x418);
        *(undefined8 *)((int)register0x00000020 + -0x420) =
             **(undefined8 **)((int)register0x00000020 + -0x170);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71ffbd;
        s_03.len = 0xf;
        s_03.str = "estimated_bytes";
        puVar8 = runtime::runtime_mapassign_faststr
                           (&map_string_uint64___Map_type,
                            *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x178),s_03);
        *puVar8 = *(undefined8 *)((int)register0x00000020 + -0x420);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71ffe6;
        s_04.len = *(int *)((int)register0x00000020 + -0x408);
        s_04.str = *(char **)((int)register0x00000020 + -0x3b0);
        puVar8 = runtime::runtime_mapassign_faststr
                           (&map_string_interface______Map_type,
                            *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x3c8),s_04);
        *puVar8 = &map_string_uint64___Map_type;
        puVar8[1] = *(undefined8 *)((int)register0x00000020 + -0x178);
        *(undefined8 *)((int)register0x00000020 + -0x450) = 0x71fee7;
        runtime::runtime_mapIterNext
                  ((internal_runtime_maps_Iter *)((int)register0x00000020 + -0x68));
      }
      *(undefined8 *)((int)register0x00000020 + -0x450) = 0x72105e;
      self = (pxcloud_next_internal_tunnel_Stats *)runtime::runtime_panicBounds();
    }
    *(pxcloud_next_internal_tunnel_Stats **)(puVar17 + 0xf0) = self;
    *(undefined8 *)(puVar17 + -8) = 0x72106c;
    runtime::runtime_morestack_noctxt();
    self = *(pxcloud_next_internal_tunnel_Stats **)(puVar17 + 0xf0);
    register0x00000020 = (BADSPACEBASE *)puVar17;
    unaff_RBP = puVar18;
  } while( true );
}

