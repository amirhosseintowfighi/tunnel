// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.LoadConfig
// address: 0x713d20
// body: available
// range: 0x713d20-0x714487 inclusive
// range: 0x7144a6-0x7144cf inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00713e95) */
/* WARNING: Removing unreachable block (ram,0x00713ee3) */
/* Golang function info: {@address 00a63988 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/config.go:79
   Golang stacktrace signature: [partial] func pxcloud-next/internal/tunnel.LoadConfig(struct? {8,
   ???}) ??? */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_LoadConfig
                (char *param_1,int param_2)

{
  int iVar1;
  char *pcVar2;
  string name;
  undefined8 *puVar3;
  bool bVar4;
  io_fs_FileMode iVar5;
  os_File *self;
  int64 iVar6;
  io_LimitedReader *piVar7;
  encoding_json_Decoder *self_00;
  undefined8 *puVar8;
  pxcloud_next_internal_tunnel_Config *ppVar9;
  sdword sVar10;
  pxcloud_next_internal_tunnel_Config *ppVar11;
  undefined8 uVar12;
  undefined8 uVar13;
  error eVar14;
  undefined1 auVar15 [16];
  multireturn_os_File___error_ mVar16;
  multireturn_io_fs_FileInfo_error_ mVar17;
  undefined8 uStack0000000000000008;
  char *pcStack00000000000000f0;
  int iStack00000000000000f8;
  undefined8 auStackY_550 [128];
  pxcloud_next_internal_tunnel_Config in_stack_fffffffffffffeb0;
  undefined1 auStack_66 [14];
  error local_58;
  code *local_28;
  os_File *local_20;
  pxcloud_next_internal_tunnel_Config *local_18;
  code **local_10;
  
  uVar12 = 0;
  uVar13 = 0;
  pcStack00000000000000f0 = param_1;
  iStack00000000000000f8 = param_2;
  while (auStack_66 + -0x6a <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  sVar10 = 3;
  puVar3 = &uStack0000000000000008;
  do {
    puVar8 = puVar3;
    *puVar8 = uVar12;
    puVar8[1] = uVar13;
    puVar8[2] = uVar12;
    puVar8[3] = uVar13;
    puVar8[4] = uVar12;
    puVar8[5] = uVar13;
    puVar8[6] = uVar12;
    puVar8[7] = uVar13;
    sVar10 = sVar10 + -1;
    puVar3 = puVar8 + 8;
  } while (sVar10 != 0);
  puVar8[8] = uVar12;
  puVar8[9] = uVar13;
  puVar8[10] = uVar12;
  puVar8[0xb] = uVar13;
  puVar8[0xb] = uVar12;
  puVar8[0xc] = uVar13;
  local_10 = (code **)uVar12;
  local_18 = runtime::runtime_newobject(&pxcloud_next_internal_tunnel_Config___Struct_type.Type);
  name.len = iStack00000000000000f8;
  name.str = pcStack00000000000000f0;
  mVar16 = os::os_OpenFile(name,0,0);
  self = mVar16.~r0;
  if (mVar16.~r1.tab != (error_itab *)0x0) {
    sVar10 = 3;
    puVar3 = &uStack0000000000000008;
    do {
      ppVar11 = local_18;
      puVar8 = puVar3;
      iVar1 = (ppVar11->Role).len;
      *puVar8 = (ppVar11->Role).str;
      puVar8[1] = iVar1;
      iVar1 = (ppVar11->Listen).len;
      puVar8[2] = (ppVar11->Listen).str;
      puVar8[3] = iVar1;
      iVar1 = (ppVar11->Peer).len;
      puVar8[4] = (ppVar11->Peer).str;
      puVar8[5] = iVar1;
      iVar1 = (ppVar11->Carrier).len;
      puVar8[6] = (ppVar11->Carrier).str;
      puVar8[7] = iVar1;
      sVar10 = sVar10 + -1;
      puVar3 = puVar8 + 8;
      local_18 = (pxcloud_next_internal_tunnel_Config *)&ppVar11->Profile;
    } while (sVar10 != 0);
    iVar1 = (ppVar11->Profile).len;
    puVar8[8] = (ppVar11->Profile).str;
    puVar8[9] = iVar1;
    iVar1 = (ppVar11->Tun).len;
    puVar8[10] = (ppVar11->Tun).str;
    puVar8[0xb] = iVar1;
    pcVar2 = (ppVar11->Address).str;
    puVar8[0xb] = (ppVar11->Tun).len;
    puVar8[0xc] = pcVar2;
    return mVar16.~r1;
  }
  local_28 = pxcloud_next_internal_tunnel_LoadConfig_deferwrap1;
  local_10 = &local_28;
  local_20 = self;
  mVar17 = os::os___File__Stat(self);
  if (mVar17.~r1.tab != (error_itab *)0x0) {
    sVar10 = 3;
    puVar3 = &uStack0000000000000008;
    ppVar11 = local_18;
    do {
      ppVar9 = ppVar11;
      puVar8 = puVar3;
      iVar1 = (ppVar9->Role).len;
      *puVar8 = (ppVar9->Role).str;
      puVar8[1] = iVar1;
      iVar1 = (ppVar9->Listen).len;
      puVar8[2] = (ppVar9->Listen).str;
      puVar8[3] = iVar1;
      iVar1 = (ppVar9->Peer).len;
      puVar8[4] = (ppVar9->Peer).str;
      puVar8[5] = iVar1;
      iVar1 = (ppVar9->Carrier).len;
      puVar8[6] = (ppVar9->Carrier).str;
      puVar8[7] = iVar1;
      sVar10 = sVar10 + -1;
      puVar3 = puVar8 + 8;
      ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
    } while (sVar10 != 0);
    iVar1 = (ppVar9->Profile).len;
    puVar8[8] = (ppVar9->Profile).str;
    puVar8[9] = iVar1;
    iVar1 = (ppVar9->Tun).len;
    puVar8[10] = (ppVar9->Tun).str;
    puVar8[0xb] = iVar1;
    pcVar2 = (ppVar9->Address).str;
    puVar8[0xb] = (ppVar9->Tun).len;
    puVar8[0xc] = pcVar2;
    local_58 = mVar17.~r1;
    (**local_10)();
    return local_58;
  }
  iVar6 = (*(mVar17.~r0.tab)->Size)(mVar17.~r0.data);
  if (0x10000 < iVar6) {
    local_58.data = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (((errors_errorString *)local_58.data)->s).len = 0x20;
    (((errors_errorString *)local_58.data)->s).str = &DAT_0082a4ab;
    sVar10 = 3;
    puVar3 = &uStack0000000000000008;
    ppVar11 = local_18;
    do {
      ppVar9 = ppVar11;
      puVar8 = puVar3;
      iVar1 = (ppVar9->Role).len;
      *puVar8 = (ppVar9->Role).str;
      puVar8[1] = iVar1;
      iVar1 = (ppVar9->Listen).len;
      puVar8[2] = (ppVar9->Listen).str;
      puVar8[3] = iVar1;
      iVar1 = (ppVar9->Peer).len;
      puVar8[4] = (ppVar9->Peer).str;
      puVar8[5] = iVar1;
      iVar1 = (ppVar9->Carrier).len;
      puVar8[6] = (ppVar9->Carrier).str;
      puVar8[7] = iVar1;
      sVar10 = sVar10 + -1;
      puVar3 = puVar8 + 8;
      ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
    } while (sVar10 != 0);
    iVar1 = (ppVar9->Profile).len;
    puVar8[8] = (ppVar9->Profile).str;
    puVar8[9] = iVar1;
    iVar1 = (ppVar9->Tun).len;
    puVar8[10] = (ppVar9->Tun).str;
    puVar8[0xb] = iVar1;
    pcVar2 = (ppVar9->Address).str;
    puVar8[0xb] = (ppVar9->Tun).len;
    puVar8[0xc] = pcVar2;
    local_58.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    (**local_10)();
    return local_58;
  }
  iVar5 = (*(mVar17.~r0.tab)->Mode)(mVar17.~r0.data);
  if ((iVar5 & 0x3f) != 0) {
    local_58.data = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (((errors_errorString *)local_58.data)->s).len = 0x3e;
    (((errors_errorString *)local_58.data)->s).str = &DAT_008343ee;
    sVar10 = 3;
    puVar3 = &uStack0000000000000008;
    ppVar11 = local_18;
    do {
      ppVar9 = ppVar11;
      puVar8 = puVar3;
      iVar1 = (ppVar9->Role).len;
      *puVar8 = (ppVar9->Role).str;
      puVar8[1] = iVar1;
      iVar1 = (ppVar9->Listen).len;
      puVar8[2] = (ppVar9->Listen).str;
      puVar8[3] = iVar1;
      iVar1 = (ppVar9->Peer).len;
      puVar8[4] = (ppVar9->Peer).str;
      puVar8[5] = iVar1;
      iVar1 = (ppVar9->Carrier).len;
      puVar8[6] = (ppVar9->Carrier).str;
      puVar8[7] = iVar1;
      sVar10 = sVar10 + -1;
      puVar3 = puVar8 + 8;
      ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
    } while (sVar10 != 0);
    iVar1 = (ppVar9->Profile).len;
    puVar8[8] = (ppVar9->Profile).str;
    puVar8[9] = iVar1;
    iVar1 = (ppVar9->Tun).len;
    puVar8[10] = (ppVar9->Tun).str;
    puVar8[0xb] = iVar1;
    pcVar2 = (ppVar9->Address).str;
    puVar8[0xb] = (ppVar9->Tun).len;
    puVar8[0xc] = pcVar2;
    local_58.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    (**local_10)();
    return local_58;
  }
  piVar7 = runtime::runtime_newobject(&io::io_LimitedReader___Struct_type.Type);
  (piVar7->R).tab = (io_Reader_itab *)&os::_os_File__implements__io_Reader__itab;
  (piVar7->R).data = self;
  piVar7->N = 0x10001;
  self_00 = runtime::runtime_newobject(&encoding/json::encoding_json_Decoder___Struct_type.Type);
  (self_00->r).tab = (io_Reader_itab *)&io::_io_LimitedReader__implements__io_Reader__itab;
  (self_00->r).data = piVar7;
  (self_00->d).disallowUnknownFields = true;
  eVar14 = (error)encoding/json::encoding_json___Decoder__Decode(self_00);
  if (eVar14.tab != (error_itab *)0x0) {
    sVar10 = 3;
    puVar3 = &uStack0000000000000008;
    ppVar11 = local_18;
    do {
      ppVar9 = ppVar11;
      puVar8 = puVar3;
      iVar1 = (ppVar9->Role).len;
      *puVar8 = (ppVar9->Role).str;
      puVar8[1] = iVar1;
      iVar1 = (ppVar9->Listen).len;
      puVar8[2] = (ppVar9->Listen).str;
      puVar8[3] = iVar1;
      iVar1 = (ppVar9->Peer).len;
      puVar8[4] = (ppVar9->Peer).str;
      puVar8[5] = iVar1;
      iVar1 = (ppVar9->Carrier).len;
      puVar8[6] = (ppVar9->Carrier).str;
      puVar8[7] = iVar1;
      sVar10 = sVar10 + -1;
      puVar3 = puVar8 + 8;
      ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
    } while (sVar10 != 0);
    iVar1 = (ppVar9->Profile).len;
    puVar8[8] = (ppVar9->Profile).str;
    puVar8[9] = iVar1;
    iVar1 = (ppVar9->Tun).len;
    puVar8[10] = (ppVar9->Tun).str;
    puVar8[0xb] = iVar1;
    pcVar2 = (ppVar9->Address).str;
    puVar8[0xb] = (ppVar9->Tun).len;
    puVar8[0xc] = pcVar2;
    (**local_10)();
    return eVar14;
  }
  runtime::runtime_newobject(&interface______Interface_type.Type);
  auVar15 = encoding/json::encoding_json___Decoder__Decode(self_00);
  if ((runtime_itab *)PTR__errors_errorString__implements__error__itab_00b25a10 == auVar15._0_8_) {
    bVar4 = runtime::runtime_ifaceeq(auVar15._0_8_,auVar15._8_8_,PTR_gostr_EOF_00b25a18);
    if (bVar4) {
      sVar10 = 3;
      puVar3 = auStackY_550 + 0x80;
      ppVar11 = local_18;
      do {
        ppVar9 = ppVar11;
        puVar8 = puVar3;
        iVar1 = (ppVar9->Role).len;
        *puVar8 = (ppVar9->Role).str;
        puVar8[1] = iVar1;
        iVar1 = (ppVar9->Listen).len;
        puVar8[2] = (ppVar9->Listen).str;
        puVar8[3] = iVar1;
        iVar1 = (ppVar9->Peer).len;
        puVar8[4] = (ppVar9->Peer).str;
        puVar8[5] = iVar1;
        iVar1 = (ppVar9->Carrier).len;
        puVar8[6] = (ppVar9->Carrier).str;
        puVar8[7] = iVar1;
        sVar10 = sVar10 + -1;
        puVar3 = puVar8 + 8;
        ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
      } while (sVar10 != 0);
      iVar1 = (ppVar9->Profile).len;
      puVar8[8] = (ppVar9->Profile).str;
      puVar8[9] = iVar1;
      iVar1 = (ppVar9->Tun).len;
      puVar8[10] = (ppVar9->Tun).str;
      puVar8[0xb] = iVar1;
      pcVar2 = (ppVar9->Address).str;
      puVar8[0xb] = (ppVar9->Tun).len;
      puVar8[0xc] = pcVar2;
      eVar14 = pxcloud_next_internal_tunnel_Config_Validate(in_stack_fffffffffffffeb0);
      sVar10 = 3;
      puVar3 = &uStack0000000000000008;
      ppVar11 = local_18;
      do {
        ppVar9 = ppVar11;
        puVar8 = puVar3;
        iVar1 = (ppVar9->Role).len;
        *puVar8 = (ppVar9->Role).str;
        puVar8[1] = iVar1;
        iVar1 = (ppVar9->Listen).len;
        puVar8[2] = (ppVar9->Listen).str;
        puVar8[3] = iVar1;
        iVar1 = (ppVar9->Peer).len;
        puVar8[4] = (ppVar9->Peer).str;
        puVar8[5] = iVar1;
        iVar1 = (ppVar9->Carrier).len;
        puVar8[6] = (ppVar9->Carrier).str;
        puVar8[7] = iVar1;
        sVar10 = sVar10 + -1;
        puVar3 = puVar8 + 8;
        ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
      } while (sVar10 != 0);
      iVar1 = (ppVar9->Profile).len;
      puVar8[8] = (ppVar9->Profile).str;
      puVar8[9] = iVar1;
      iVar1 = (ppVar9->Tun).len;
      puVar8[10] = (ppVar9->Tun).str;
      puVar8[0xb] = iVar1;
      pcVar2 = (ppVar9->Address).str;
      puVar8[0xb] = (ppVar9->Tun).len;
      puVar8[0xc] = pcVar2;
      (**local_10)();
      return eVar14;
    }
  }
  local_58.data = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (((errors_errorString *)local_58.data)->s).len = 0x1b;
  (((errors_errorString *)local_58.data)->s).str = &DAT_00827db3;
  sVar10 = 3;
  puVar3 = &uStack0000000000000008;
  ppVar11 = local_18;
  do {
    ppVar9 = ppVar11;
    puVar8 = puVar3;
    iVar1 = (ppVar9->Role).len;
    *puVar8 = (ppVar9->Role).str;
    puVar8[1] = iVar1;
    iVar1 = (ppVar9->Listen).len;
    puVar8[2] = (ppVar9->Listen).str;
    puVar8[3] = iVar1;
    iVar1 = (ppVar9->Peer).len;
    puVar8[4] = (ppVar9->Peer).str;
    puVar8[5] = iVar1;
    iVar1 = (ppVar9->Carrier).len;
    puVar8[6] = (ppVar9->Carrier).str;
    puVar8[7] = iVar1;
    sVar10 = sVar10 + -1;
    puVar3 = puVar8 + 8;
    ppVar11 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
  } while (sVar10 != 0);
  iVar1 = (ppVar9->Profile).len;
  puVar8[8] = (ppVar9->Profile).str;
  puVar8[9] = iVar1;
  iVar1 = (ppVar9->Tun).len;
  puVar8[10] = (ppVar9->Tun).str;
  puVar8[0xb] = iVar1;
  pcVar2 = (ppVar9->Address).str;
  puVar8[0xb] = (ppVar9->Tun).len;
  puVar8[0xc] = pcVar2;
  local_58.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  (**local_10)();
  return local_58;
}

