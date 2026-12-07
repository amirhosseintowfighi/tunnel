// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).WriteStatus
// address: 0x718740
// body: available
// range: 0x718740-0x718a11 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63fa8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:62
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).WriteStatus(8) ???
   Golang signature [params_missing, return_info_missing]: func (*Stats) WriteStatus(???) ???
   Golang method in type {@address 008006c0 *tunnel.Stats} */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__WriteStatus
                (pxcloud_next_internal_tunnel_Stats *self)

{
  pxcloud_next_internal_tunnel_Stats *ppVar1;
  string val;
  string newname;
  undefined8 *puVar2;
  pxcloud_next_internal_tunnel_Stats **pppVar3;
  unsafe_Pointer pvVar4;
  uint8 *puVar5;
  undefined8 *puVar6;
  uint uVar7;
  pxcloud_next_internal_tunnel_Stats **pppVar8;
  sdword sVar9;
  unsafe_Pointer in_RBX;
  uint uVar10;
  unsafe_Pointer extraout_RBX;
  undefined8 uVar11;
  undefined8 uVar12;
  any v;
  string sVar13;
  error eVar14;
  string format;
  string name;
  string oldname;
  __uint8 _Var15;
  multireturn___byte_error_ mVar16;
  __any a;
  __byte data;
  pxcloud_next_internal_tunnel_Stats *self_spill;
  char *in_stack_000000d0;
  int in_stack_000000d8;
  pxcloud_next_internal_tunnel_Stats *in_stack_000000f0;
  undefined8 local_170;
  undefined8 uStack_168;
  undefined8 local_160;
  undefined8 uStack_158;
  uint64 local_150;
  undefined1 local_f0 [112];
  int local_80;
  int local_78;
  uint local_70;
  uint64 local_68;
  uint local_60;
  undefined8 local_58;
  undefined8 uStack_50;
  undefined8 local_48;
  undefined8 uStack_40;
  char *local_38;
  uint8 *local_30;
  internal_abi_Type *local_28;
  unsafe_Pointer pvStack_20;
  internal_abi_Type *local_18;
  unsafe_Pointer pvStack_10;
  
  uVar11 = 0;
  uVar12 = 0;
  while (local_f0 <= CURRENT_G.stackguard0) {
    in_stack_000000f0 = self;
    runtime::runtime_morestack_noctxt();
    self = in_stack_000000f0;
    in_RBX = extraout_RBX;
  }
  if (in_stack_000000d8 == 0) {
    eVar14.data = in_RBX;
    eVar14.tab = (error_itab *)self;
    return eVar14;
  }
  sVar9 = 3;
  puVar2 = &local_170;
  pppVar3 = &self_spill;
  do {
    pppVar8 = pppVar3;
    puVar6 = puVar2;
    ppVar1 = pppVar8[1];
    *puVar6 = *pppVar8;
    puVar6[1] = ppVar1;
    ppVar1 = pppVar8[3];
    puVar6[2] = pppVar8[2];
    puVar6[3] = ppVar1;
    ppVar1 = pppVar8[5];
    puVar6[4] = pppVar8[4];
    puVar6[5] = ppVar1;
    ppVar1 = pppVar8[7];
    puVar6[6] = pppVar8[6];
    puVar6[7] = ppVar1;
    sVar9 = sVar9 + -1;
    puVar2 = puVar6 + 8;
    pppVar3 = pppVar8 + 8;
  } while (sVar9 != 0);
  ppVar1 = pppVar8[9];
  puVar6[8] = pppVar8[8];
  puVar6[9] = ppVar1;
  ppVar1 = pppVar8[0xb];
  puVar6[10] = pppVar8[10];
  puVar6[0xb] = ppVar1;
  ppVar1 = pppVar8[0xc];
  puVar6[0xb] = pppVar8[0xb];
  puVar6[0xc] = ppVar1;
  pvVar4 = (unsafe_Pointer)pxcloud_next_internal_tunnel___Stats__Snapshot(self);
  v.data = pvVar4;
  v.tab = (interface____itab *)&map_string_interface______Map_type;
  mVar16 = encoding/json::encoding_json_Marshal(v);
  local_70 = mVar16.~r0.cap;
  local_78 = mVar16.~r0.len;
  local_30 = mVar16.~r0.array;
  if (mVar16.~r1.tab != (error_itab *)0x0) {
    return mVar16.~r0._0_16_;
  }
  sVar13.len = in_stack_000000d8;
  sVar13.str = in_stack_000000d0;
  sVar13 = internal/filepathlite::internal_filepathlite_Dir(sVar13);
  eVar14 = os::os_MkdirAll(sVar13,0x1c0);
  if (eVar14.tab != (error_itab *)0x0) {
    return eVar14;
  }
  local_60 = local_78 + 1;
  local_170 = 0x27;
  uStack_158 = 0;
  uStack_168 = uVar11;
  local_160 = uVar12;
  syscall::syscall_rawSyscallNoError(local_60,eVar14.data);
  uVar11 = 0;
  uVar12 = 0;
  local_68 = local_150;
  local_28 = (internal_abi_Type *)0x0;
  pvStack_20 = (unsafe_Pointer)0x0;
  local_18 = (internal_abi_Type *)0x0;
  pvStack_10 = (unsafe_Pointer)0x0;
  val.len = in_stack_000000d8;
  val.str = in_stack_000000d0;
  pvStack_20 = runtime::runtime_convTstring(val);
  local_28 = &string___String_type;
  pvStack_10 = runtime::runtime_convT64(local_68);
  local_18 = &int___Int_type;
  format.len = 9;
  format.str = "%s.tmp-%d";
  a.len = 2;
  a.array = (any *)&local_28;
  a.cap = 2;
  name = fmt::fmt_Sprintf(format,a);
  local_80 = name.len;
  local_38 = name.str;
  uVar10 = local_60;
  if (local_70 < local_60) {
    if (((int)local_60 < 0x21) && (local_78 == 0)) {
      puVar5 = (uint8 *)&local_58;
      uVar7 = 0x20;
      local_58 = uVar11;
      uStack_50 = uVar12;
      local_48 = uVar11;
      uStack_40 = uVar12;
    }
    else {
      _Var15 = runtime::runtime_growslice(local_30,local_60,local_70,1,&uint8___Uint8_type);
      uVar7 = _Var15.cap;
      uVar10 = _Var15.len;
      puVar5 = _Var15.array;
      name.len = local_80;
      name.str = local_38;
    }
  }
  else {
    uVar7 = local_70;
    puVar5 = local_30;
  }
  local_80 = name.len;
  local_38 = name.str;
  puVar5[uVar10 - 1] = 10;
  data.len = uVar10;
  data.array = puVar5;
  data.cap = uVar7;
  eVar14 = os::os_WriteFile(name,data,0x180);
  if (eVar14.tab == (error_itab *)0x0) {
    newname.len = in_stack_000000d8;
    newname.str = in_stack_000000d0;
    oldname.len = local_80;
    oldname.str = local_38;
    eVar14 = os::os_rename(oldname,newname);
  }
  return eVar14;
}

