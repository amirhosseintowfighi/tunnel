// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).Snapshot
// address: 0x717d20
// body: available
// range: 0x717d20-0x718728 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00718613) */
/* WARNING: Removing unreachable block (ram,0x00718497) */
/* WARNING: Removing unreachable block (ram,0x007183ac) */
/* WARNING: Removing unreachable block (ram,0x007182b7) */
/* WARNING: Removing unreachable block (ram,0x007181cc) */
/* WARNING: Removing unreachable block (ram,0x007180dc) */
/* WARNING: Removing unreachable block (ram,0x00717fcf) */
/* WARNING: Removing unreachable block (ram,0x00717ec3) */
/* WARNING: Removing unreachable block (ram,0x00717dd8) */
/* WARNING: Removing unreachable block (ram,0x00717d8e) */
/* WARNING: Removing unreachable block (ram,0x00717e4d) */
/* WARNING: Removing unreachable block (ram,0x00717f35) */
/* WARNING: Removing unreachable block (ram,0x0071806f) */
/* WARNING: Removing unreachable block (ram,0x00718151) */
/* WARNING: Removing unreachable block (ram,0x00718242) */
/* WARNING: Removing unreachable block (ram,0x00718331) */
/* WARNING: Removing unreachable block (ram,0x00718422) */
/* WARNING: Removing unreachable block (ram,0x0071852c) */
/* WARNING: Removing unreachable block (ram,0x007186e2) */
/* Golang function info: {@address 00a63f50 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:59
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).Snapshot(8) ???
   Golang signature [params_missing, return_info_missing]: func (*Stats) Snapshot(???) ???
   Golang method in type {@address 008006c0 *tunnel.Stats} */

internal_runtime_maps_Map *
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__Snapshot
          (pxcloud_next_internal_tunnel_Stats *self)

{
  pxcloud_next_internal_tunnel_Stats *ppVar1;
  pxcloud_next_internal_tunnel_Stats **pppVar2;
  undefined8 *puVar3;
  uint uVar4;
  undefined8 *puVar5;
  pxcloud_next_internal_tunnel_Stats **pppVar6;
  sdword sVar7;
  interface____itab *piVar8;
  unsafe_Pointer pvVar9;
  string sVar10;
  time_Time tVar11;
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
  pxcloud_next_internal_tunnel_Stats *self_spill;
  undefined1 in_stack_00000038 [16];
  undefined1 in_stack_00000048 [16];
  byte in_stack_000000c8;
  pxcloud_next_internal_tunnel_Stats *ppStack00000000000000f0;
  undefined8 local_150 [16];
  undefined1 local_d0 [112];
  uint local_60;
  interface____itab *local_58;
  unsafe_Pointer pvStack_50;
  interface____itab *local_48;
  unsafe_Pointer pvStack_40;
  uint local_38;
  int local_30;
  undefined8 local_28;
  undefined8 local_20;
  unsafe_Pointer local_18;
  internal_runtime_maps_Map *local_10;
  
  piVar8 = (interface____itab *)0x0;
  pvVar9 = (unsafe_Pointer)0x0;
  ppStack00000000000000f0 = self;
  while (local_d0 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_10 = runtime::runtime_makemap
                       (&map_string_interface______Map_type,0x13,(internal_runtime_maps_Map *)0x0);
  sVar10.len = 6;
  sVar10.str = "engine";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,sVar10);
  *puVar3 = &string___String_type;
  puVar3[1] = &gostr_Rakhsh;
  s.len = 7;
  s.str = "version";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s);
  *puVar3 = &string___String_type;
  puVar3[1] = &gostr_0_1_1_license_rc_1;
  local_18 = runtime::runtime_convTstring((string)in_stack_00000038);
  s_00.len = 7;
  s_00.str = "carrier";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_00);
  *puVar3 = &string___String_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convTstring((string)in_stack_00000048);
  s_01.len = 7;
  s_01.str = "profile";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_01);
  *puVar3 = &string___String_type;
  puVar3[1] = local_18;
  local_60 = (uint)in_stack_000000c8;
  s_02.len = 0xd;
  s_02.str = "tcp_datagrams";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_02);
  *puVar3 = &bool___Bool_type;
  puVar3[1] = &DAT_0084d5a0 + local_60 * 8;
  local_48 = (ppStack00000000000000f0->Phase).v.tab;
  if ((local_48 == (interface____itab *)0x0) || (local_48 == (interface____itab *)&DAT_00b5670b)) {
    local_48 = piVar8;
    pvStack_40 = pvVar9;
  }
  else {
    pvStack_40 = (ppStack00000000000000f0->Phase).v.data;
  }
  s_03.len = 5;
  s_03.str = "state";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_03);
  *puVar3 = local_48;
  puVar3[1] = pvStack_40;
  local_58 = (ppStack00000000000000f0->LastError).v.tab;
  if ((local_58 == (interface____itab *)0x0) || (local_58 == (interface____itab *)&DAT_00b5670b)) {
    local_58 = piVar8;
    pvStack_50 = pvVar9;
  }
  else {
    pvStack_50 = (ppStack00000000000000f0->LastError).v.data;
  }
  s_04.len = 10;
  s_04.str = "last_error";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_04);
  *puVar3 = local_58;
  puVar3[1] = pvStack_50;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->TX).v);
  s_05.len = 8;
  s_05.str = "tx_bytes";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_05);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->RX).v);
  s_06.len = 8;
  s_06.str = "rx_bytes";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_06);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->DirectTX).v);
  s_07.len = 0xe;
  s_07.str = "direct_packets";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_07);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->BulkTX).v);
  s_08.len = 0x10;
  s_08.str = "bulk_tcp_packets";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_08);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->ReliableTX).v);
  s_09.len = 0x10;
  s_09.str = "reliable_packets";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_09);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->Drops).v);
  s_10.len = 0xb;
  s_10.str = "queue_drops";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_10);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->CarrierSendDrops).v);
  s_11.len = 0x12;
  s_11.str = "carrier_send_drops";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_11);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->Invalid).v);
  s_12.len = 0xf;
  s_12.str = "invalid_packets";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_12);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64((ppStack00000000000000f0->Connections).v);
  s_13.len = 8;
  s_13.str = "sessions";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_13);
  *puVar3 = &uint64___Uint64_type;
  puVar3[1] = local_18;
  local_18 = runtime::runtime_convT64
                       ((uint64)((double)(ppStack00000000000000f0->RTT).v / 1000000.0));
  s_14.len = 6;
  s_14.str = "rtt_ms";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_14);
  *puVar3 = &float64___Float64_type;
  puVar3[1] = local_18;
  tVar11 = time::time_Now();
  local_30 = tVar11.ext;
  uVar4 = tVar11.wall;
  local_38 = uVar4;
  if ((int)uVar4 < 0) {
    local_38 = (uint)((dword)tVar11.wall & 0x3fffffff);
    local_30 = ((uVar4 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
  }
  local_28 = 0;
  tVar11.ext = local_30;
  tVar11.wall = local_38;
  tVar11.loc = (time_Location *)0x0;
  sVar10 = (string)time::time_Time_Format(tVar11);
  local_18 = runtime::runtime_convTstring(sVar10);
  s_15.len = 10;
  s_15.str = "updated_at";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_15);
  *puVar3 = &string___String_type;
  puVar3[1] = local_18;
  sVar7 = 3;
  puVar3 = local_150;
  pppVar2 = &self_spill;
  do {
    pppVar6 = pppVar2;
    puVar5 = puVar3;
    ppVar1 = pppVar6[1];
    *puVar5 = *pppVar6;
    puVar5[1] = ppVar1;
    ppVar1 = pppVar6[3];
    puVar5[2] = pppVar6[2];
    puVar5[3] = ppVar1;
    ppVar1 = pppVar6[5];
    puVar5[4] = pppVar6[4];
    puVar5[5] = ppVar1;
    ppVar1 = pppVar6[7];
    puVar5[6] = pppVar6[6];
    puVar5[7] = ppVar1;
    sVar7 = sVar7 + -1;
    puVar3 = puVar5 + 8;
    pppVar2 = pppVar6 + 8;
  } while (sVar7 != 0);
  ppVar1 = pppVar6[9];
  puVar5[8] = pppVar6[8];
  puVar5[9] = ppVar1;
  ppVar1 = pppVar6[0xb];
  puVar5[10] = pppVar6[10];
  puVar5[0xb] = ppVar1;
  ppVar1 = pppVar6[0xc];
  puVar5[0xb] = pppVar6[0xb];
  puVar5[0xc] = ppVar1;
  local_20 = pxcloud_next_internal_tunnel___Stats__diagnosticSnapshot(ppStack00000000000000f0);
  s_16.len = 0xb;
  s_16.str = "diagnostics";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,local_10,s_16);
  *puVar3 = &map_string_interface______Map_type;
  puVar3[1] = local_20;
  return local_10;
}

