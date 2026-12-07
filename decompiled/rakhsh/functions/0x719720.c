// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*muxPC).WriteTo
// address: 0x719720
// body: available
// range: 0x719720-0x719987 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64208 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:202
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*muxPC).WriteTo(8, struct? {8, 8,
   8}, struct? {8, 8}) ???
   Golang signature [from_rtti_method]: func (*muxPC) WriteTo([]uint8, net.Addr) (int, error)
   Golang method in type {@address 007f2640 *tunnel.muxPC} */

multireturn_int_error_
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___muxPC__WriteTo
          (pxcloud_next_internal_tunnel_muxPC *self,__uint8 param_2,net_Addr param_3)

{
  sync_atomic_Uint64 *psVar1;
  runtime_hchan *c;
  pxcloud_next_internal_tunnel_Stats *ppVar2;
  undefined1 auVar3 [24];
  bool bVar4;
  <_chan_struct___ c_00;
  uint8 (*oldPtr) [1];
  uint uVar5;
  errors_errorString *peVar6;
  uint num;
  uint64 uVar7;
  bool bVar8;
  undefined8 uVar9;
  undefined8 uVar10;
  __uint8 _Var11;
  time_Time tVar12;
  multireturn_int_error_ mVar13;
  multireturn_bool_bool_ mVar14;
  pxcloud_next_internal_tunnel_muxPC *self_spill;
  __uint8 param_2_spill;
  net_Addr param_3_spill;
  uint8 (*local_48) [1];
  int iStack_40;
  int local_38;
  uint64 uStack_30;
  int64 local_28;
  time_Location *ptStack_20;
  undefined8 local_18;
  undefined8 uStack_10;
  
  num = param_2.len;
  uVar9 = 0;
  uVar10 = 0;
  while (&local_18 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  uVar5 = num + 1;
  if (0x488 < (int)uVar5) {
    peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar6->s).len = 0x15;
    (peVar6->s).str =
         "KCP frame exceeds MTUobserved_peak_packetsconfigure TUN: %s: %wblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expired/proc/self/setgroups"
    ;
    mVar13.~r1.data = peVar6;
    mVar13.~r0 = SUB168(ZEXT816(0x83d800) << 0x40,0);
    mVar13.~r1.tab = (error_itab *)SUB168(ZEXT816(0x83d800) << 0x40,8);
    return mVar13;
  }
  c_00 = (*((self->ctx).tab)->Done)((self->ctx).data);
  mVar14 = runtime::runtime_selectnbrecv((unsafe_Pointer)0x0,c_00);
  if (mVar14.~r0 != false) {
    auVar3._8_8_ = PTR_DAT_00b25e08;
    auVar3._0_8_ = PTR_internal_poll_errNetClosing__implements__error__itab_00b25e00;
    auVar3._16_8_ = 0;
    return (multireturn_int_error_)(auVar3 << 0x40);
  }
  oldPtr = runtime::runtime_newobject(&_1_uint8___Array_type.Type);
  (*oldPtr)[0] = 1;
  if (uVar5 < 2) {
    local_38 = 1;
    iStack_40 = 1;
  }
  else {
    _Var11 = runtime::runtime_growslice(oldPtr,uVar5,1,num,&uint8___Uint8_type);
    local_38 = _Var11.cap;
    iStack_40 = _Var11.len;
    oldPtr = (uint8 (*) [1])_Var11.array;
  }
  runtime::runtime_memmove(oldPtr + 1,param_2.array,num);
  c = self->wire;
  tVar12 = time::time_Now();
  ptStack_20 = tVar12.loc;
  local_28 = tVar12.ext;
  uStack_30 = tVar12.wall;
  local_48 = oldPtr;
  local_18 = uVar9;
  uStack_10 = uVar10;
  bVar4 = runtime::runtime_selectnbsend(c,&local_48);
  if (bVar4) {
    uVar5 = runtime::runtime_chanlen(self->wire);
    ppVar2 = self->stats;
    uVar7 = (ppVar2->diag).peaks[5].v;
    while (uVar7 < uVar5) {
      psVar1 = (ppVar2->diag).peaks + 5;
      LOCK();
      bVar8 = uVar7 == psVar1->v;
      if (bVar8) {
        psVar1->v = uVar5;
      }
      UNLOCK();
      if (bVar8) break;
      uVar7 = (ppVar2->diag).peaks[5].v;
    }
  }
  else {
    ppVar2 = self->stats;
    LOCK();
    psVar1 = &ppVar2->Drops;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
    LOCK();
    psVar1 = (ppVar2->diag).drops + 9;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
  }
  return (multireturn_int_error_)ZEXT824(num);
}

