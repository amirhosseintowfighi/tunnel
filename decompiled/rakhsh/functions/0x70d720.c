// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*rawConn).WriteTo
// address: 0x70d720
// body: available
// range: 0x70d720-0x70daa7 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070d9ce) */
/* Golang function info: {@address 00a62230 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/raw_linux.go:93
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*rawConn).WriteTo(8, struct? {8,
   8, 8}, struct? {8, 8}) ???
   Golang signature [from_rtti_method]: func (*rawConn) WriteTo([]uint8, net.Addr) (int, error)
   Golang method in type {@address 007fd8e0 *carrier.rawConn} */

multireturn_int_error_
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___rawConn__WriteTo
          (pxcloud_next_internal_carrier_rawConn *self,__uint8 param_2,net_Addr param_3)

{
  int iVar1;
  uint8 *puVar2;
  undefined1 auVar3 [24];
  undefined1 auVar4 [24];
  undefined1 auVar5 [24];
  undefined1 auVar6 [24];
  errors_errorString *peVar7;
  undefined8 extraout_RAX;
  net_IPAddr *pnVar8;
  undefined8 extraout_RAX_00;
  undefined8 extraout_RCX;
  unsafe_Pointer extraout_RCX_00;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 extraout_RSI;
  int extraout_RDI;
  error eVar9;
  string format;
  multireturn_int_error_ mVar10;
  __byte b;
  __any a;
  pxcloud_next_internal_carrier_rawConn *self_spill;
  __uint8 param_2_spill;
  net_Addr param_3_spill;
  undefined8 local_78;
  undefined8 local_70;
  undefined8 local_68;
  undefined8 local_60;
  pxcloud_next_internal_carrier_endpoint *local_58;
  internal_abi_Type *local_50;
  unsafe_Pointer pvStack_48;
  uint8 *local_40;
  int iStack_38;
  int local_30;
  uint8 *puStack_28;
  int local_20;
  int iStack_18;
  undefined8 local_10;
  
  while (&local_58 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_58 = &self->ep;
  local_40 = (local_58->localIP).array;
  iStack_38 = (self->ep).localIP.len;
  local_30 = (self->ep).localIP.cap;
  puStack_28 = (self->ep).peerIP.array;
  local_20 = (self->ep).peerIP.len;
  iStack_18 = (self->ep).peerIP.cap;
  local_10._0_2_ = (self->ep).localPort;
  local_10._2_2_ = (self->ep).peerPort;
  local_10._4_4_ = *(undefined4 *)&(self->ep).field_0x34;
  eVar9 = pxcloud_next_internal_carrier_endpoint_checkPeer
                    (local_40,iStack_38,local_30,puStack_28,local_20,iStack_18,local_10 & 0xffff,
                     local_10._2_2_,iStack_18,param_3.tab,param_3.data);
  if (eVar9.tab != (error_itab *)0x0) {
    auVar6._16_8_ = 0;
    auVar6._0_8_ = eVar9.tab;
    auVar6._8_8_ = eVar9.data;
    return (multireturn_int_error_)(auVar6 << 0x40);
  }
  if (0x578 < param_2.len) {
    auVar5._8_8_ = PTR_gostr_raw_TCP_carrier_payload_exceeds_1_00b266c8;
    auVar5._0_8_ = PTR__errors_errorString__implements__error__itab_00b266c0;
    auVar5._16_8_ = 0;
    return (multireturn_int_error_)(auVar5 << 0x40);
  }
  local_78 = 0;
  b.len = 8;
  b.array = (uint8 *)&local_78;
  b.cap = 8;
  mVar10 = crypto/rand::crypto_rand_Read(b);
  pvStack_48 = mVar10.~r1.data;
  if (mVar10.~r1.tab == (error_itab *)0x0) {
    local_40 = (local_58->localIP).array;
    iStack_38 = (local_58->localIP).len;
    local_30 = (local_58->localIP).cap;
    puStack_28 = (local_58->peerIP).array;
    local_20 = (local_58->peerIP).len;
    iStack_18 = (local_58->peerIP).cap;
    local_10._0_2_ = local_58->localPort;
    local_10._2_2_ = local_58->peerPort;
    local_10._4_4_ = *(undefined4 *)&local_58->field_0x34;
    pxcloud_next_internal_carrier_marshalSegment
              (local_40,iStack_38,local_30,puStack_28,local_20,iStack_18,local_10 & 0xffff,
               local_10._2_2_,
               (dword)local_78 >> 0x18 | ((dword)local_78 & 0xff0000) >> 8 |
               ((dword)local_78 & 0xff00) << 8 | (dword)local_78 << 0x18,param_2.array,param_2.len,
               param_2.cap,
               local_78._4_4_ >> 0x18 | (local_78._4_4_ & 0xff0000) >> 8 |
               (local_78._4_4_ & 0xff00) << 8 | local_78._4_4_ << 0x18);
    if (extraout_RDI == 0) {
      local_70 = extraout_RBX;
      local_68 = extraout_RCX;
      local_60 = extraout_RAX;
      pnVar8 = runtime::runtime_newobject(&net::net_IPAddr___Struct_type.Type);
      iVar1 = (self->ep).peerIP.cap;
      puVar2 = (self->ep).peerIP.array;
      (pnVar8->IP).len = (self->ep).peerIP.len;
      (pnVar8->IP).cap = iVar1;
      (pnVar8->IP).array = puVar2;
      net::net___IPConn__WriteToIP(self->socket);
      pxcloud_next_internal_carrier___rawConn__finishWrite(self);
      mVar10.~r1.tab = (error_itab *)extraout_RBX_00;
      mVar10.~r0 = extraout_RAX_00;
      mVar10.~r1.data = extraout_RCX_00;
      return mVar10;
    }
    auVar4._8_8_ = extraout_RSI;
    auVar4._0_8_ = extraout_RDI;
    auVar4._16_8_ = 0;
    return (multireturn_int_error_)(auVar4 << 0x40);
  }
  local_50 = (mVar10.~r1.tab)->Type;
  format.len = 0x1d;
  format.str = "raw TCP header randomness: %w";
  a.len = 1;
  a.array = (any *)&local_50;
  a.cap = 1;
  eVar9 = fmt::fmt_errorf(format,a);
  if (eVar9.tab == (error_itab *)0x0) {
    peVar7 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar7->s).len = 0x1d;
    (peVar7->s).str = "raw TCP header randomness: %w";
    eVar9.data = peVar7;
    eVar9.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  }
  auVar3._16_8_ = 0;
  auVar3._0_8_ = eVar9.tab;
  auVar3._8_8_ = eVar9.data;
  return (multireturn_int_error_)(auVar3 << 0x40);
}

