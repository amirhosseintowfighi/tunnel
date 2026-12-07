// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.check
// address: 0x56e3c0
// body: available
// range: 0x56e3c0-0x56e7dd inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a2a5a8 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:221
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.check(struct? {8, 8}, struct?
   {8, 8}, struct? {8, 8}, struct? {8, 8, 8}) ??? */

error_itab *
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_check
          (undefined8 param_1,undefined8 param_2,char *param_3,int param_4,char *param_5,int param_6
          ,uint param_7,int param_8,undefined8 param_9)

{
  string hostport;
  uint64 *puVar1;
  undefined8 extraout_RAX;
  undefined8 extraout_RAX_00;
  undefined8 extraout_RAX_01;
  uint64 *puVar2;
  net_Addr *pnVar3;
  undefined1 *puVar4;
  error_itab *peVar5;
  sdword sVar6;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  int iVar7;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 extraout_RBX_01;
  error_itab *extraout_RDI;
  error_itab *extraout_RDI_00;
  error_itab *extraout_RDI_01;
  uint64 uVar8;
  uint64 uVar9;
  string sVar10;
  multireturn___net_Addr_error_ mVar11;
  multireturn_string_string_error_ mVar12;
  multireturn_net_IP_net_IPNet___error_ mVar13;
  undefined8 uStack0000000000000008;
  undefined8 uStack0000000000000010;
  char *pcStack0000000000000018;
  char *pcStack0000000000000028;
  int iStack0000000000000030;
  undefined8 uStack0000000000000048;
  undefined1 local_1a0 [8];
  int local_198;
  int local_190;
  undefined8 local_188;
  undefined8 local_180;
  undefined8 local_178;
  undefined8 local_170;
  undefined8 local_168;
  undefined8 local_160;
  int local_158;
  int local_150;
  int local_148;
  uint local_140;
  char *local_138;
  char *local_130;
  undefined8 local_128;
  undefined8 local_120;
  undefined8 local_118;
  net_Addr *local_110;
  net_Addr *local_108;
  uint64 local_100 [25];
  internal_runtime_maps_Map local_38;
  
  uVar8 = 0;
  uVar9 = 0;
  uStack0000000000000008 = param_1;
  pcStack0000000000000018 = param_3;
  uStack0000000000000010 = param_2;
  pcStack0000000000000028 = param_5;
  iStack0000000000000030 = param_6;
  uStack0000000000000048 = param_9;
  while (local_1a0 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  sVar10.len = param_4;
  sVar10.str = pcStack0000000000000018;
  local_148 = param_8;
  local_140 = param_7;
  mVar12 = net::net_SplitHostPort(sVar10);
  local_190 = mVar12.~r0.len;
  local_130 = mVar12.~r0.str;
  if (mVar12.~r2.tab != (error_itab *)0x0) {
    return mVar12.~r2.tab;
  }
  hostport.len = iStack0000000000000030;
  hostport.str = pcStack0000000000000028;
  mVar12 = net::net_SplitHostPort(hostport);
  local_198 = mVar12.~r0.len;
  local_138 = mVar12.~r0.str;
  if (mVar12.~r2.tab != (error_itab *)0x0) {
    return mVar12.~r2.tab;
  }
  pxcloud_next_internal_entitlement_readLimited
            ("/etc/pxcloud/license.json",0x19,mVar12.~r1.str,mVar12.~r1.len);
  if (extraout_RDI != (error_itab *)0x0) {
    return extraout_RDI;
  }
  local_168 = extraout_RBX;
  local_160 = extraout_RCX;
  local_118 = extraout_RAX;
  pxcloud_next_internal_entitlement_readLimited("/etc/pxcloud/license-identity.json",0x22);
  if (extraout_RDI_00 != (error_itab *)0x0) {
    return extraout_RDI_00;
  }
  local_178 = extraout_RBX_00;
  local_170 = extraout_RCX_00;
  local_120 = extraout_RAX_00;
  encoding/base64::encoding_base64___Encoding__DecodeString(DAT_00b33e00);
  if (extraout_RDI_01 != (error_itab *)0x0) {
    return extraout_RDI_01;
  }
  local_188 = extraout_RBX_01;
  local_180 = extraout_RCX_01;
  local_128 = extraout_RAX_01;
  mVar11 = net::net_InterfaceAddrs();
  local_158 = mVar11.~r0.len;
  local_110 = mVar11.~r0.array;
  if (mVar11.~r1.tab != (error_itab *)0x0) {
    return mVar11.~r1.tab;
  }
  sVar6 = 3;
  puVar1 = local_100;
  local_38.used = uVar8;
  local_38.seed = uVar9;
  local_38.dirLen = uVar9;
  local_38._32_8_ = uVar8;
  local_38.clearSeq = uVar9;
  do {
    puVar2 = puVar1;
    *puVar2 = uVar8;
    puVar2[1] = uVar9;
    puVar2[2] = uVar8;
    puVar2[3] = uVar9;
    puVar2[4] = uVar8;
    puVar2[5] = uVar9;
    puVar2[6] = uVar8;
    puVar2[7] = uVar9;
    sVar6 = sVar6 + -1;
    puVar1 = puVar2 + 8;
  } while (sVar6 != 0);
  puVar2[7] = uVar8;
  puVar2[8] = uVar9;
  local_100[0] = 0x8080808080808080;
  local_38.dirPtr = local_100;
  local_38.seed = runtime::runtime_rand();
  iVar7 = 0;
  pnVar3 = local_110;
  while (iVar7 < local_158) {
    local_150 = iVar7;
    local_108 = pnVar3;
    sVar10 = (*pnVar3->tab->String)(pnVar3->data);
    mVar13 = net::net_ParseCIDR(sVar10);
    if (mVar13.~r2.tab == (error_itab *)0x0) {
      sVar10 = net::net_IP_String(mVar13.~r0);
      puVar4 = runtime::runtime_mapassign_faststr(&map_string_bool___Map_type,&local_38,sVar10);
      *puVar4 = 1;
    }
    pnVar3 = local_108 + 1;
    iVar7 = local_150 + 1;
  }
  if ((int)local_140 < 0) {
    iVar7 = ((local_140 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
  }
  else {
    iVar7 = local_148;
  }
  peVar5 = (error_itab *)
           pxcloud_next_internal_entitlement_verify
                     (local_118,local_168,local_160,local_120,local_178,local_170,local_128,
                      local_188,local_180,uStack0000000000000008,uStack0000000000000010,local_130,
                      local_190,local_138,local_198,&local_38,iVar7 + -0xe7791f700);
  return peVar5;
}

